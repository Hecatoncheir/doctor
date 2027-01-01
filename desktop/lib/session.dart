import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:grpc/grpc.dart';

import 'generated/desktop.pbgrpc.dart';

typedef Sample = ({int time, double? value});

double? metric(Reading? row, String key) =>
    row?.metrics.where((m) => m.key == key).firstOrNull?.value;

double? percent(Reading? row) {
  if (row == null) return null;
  if (row.hasUsedPercent()) return row.usedPercent;
  return row.metrics
      .where(
        (m) => m.unit == '%' || m.key == 'total' || m.key.endsWith('.usage'),
      )
      .firstOrNull
      ?.value;
}

class DoctorSession extends ChangeNotifier {
  String get executable =>
      Platform.environment['DOCTOR_BIN'] ??
      File(Platform.resolvedExecutable).parent.uri
          .resolve('doctor')
          .toFilePath();

  String get mcpInstructions {
    final command = executable;
    final path = command.contains(Platform.pathSeparator)
        ? File(command).absolute.path
        : command;
    final config = jsonEncode({
      'command': path,
      'args': ['mcp'],
    });
    return '''Подключи локальный MCP-сервер Doctor к текущему ИИ-клиенту для моего пользователя.
Имя сервера — doctor. Используй транспорт stdio и следующие параметры запуска в формате JSON.
$config

Используй формат настроек этого клиента. В Codex это раздел [mcp_servers.doctor]. Сначала проверь существующее подключение. Если оно уже настроено, обнови только команду и аргументы при необходимости. Сохрани остальные настройки и не создавай дубликат.

Запускай сервер без повышения прав, в том же пользовательском сеансе, что и Doctor Desktop. Переподключи сервер и вызови doctor_list через MCP. Сообщи версию Doctor и число доступных проверок. Если нет доступа к настройкам или нужен перезапуск клиента, объясни, что мне сделать для завершения подключения. Не применяй планы и не изменяй систему.''';
  }

  final rows = <String, Reading>{};
  final events = <Event>[];
  final cursor = Cursor();
  Process? _process;
  ClientChannel? _channel;
  DesktopClient? _client;
  bool _closed = false;
  bool online = false;
  bool checking = false;
  String? problem;
  String? connectionError;
  DateTime? last;
  int revision = 0;

  final liveRows = <String, Reading>{};
  final samples = <String, List<Sample>>{};
  bool paused = false;
  String? liveError;
  StreamSubscription<Reading>? _live;
  Timer? _retry;

  void addReading(Reading row) {
    liveRows[row.id] = row;
    if (!const {
      'system.memory',
      'storage.space',
      'gpu.usage',
      'cpu.usage',
    }.contains(row.id)) {
      return;
    }
    final data = samples.putIfAbsent(row.id, () => []);
    final now = row.unixMs.toInt();
    if (data.isNotEmpty && now <= data.last.time) data.clear();
    data.removeWhere((s) => s.time < now - 900000);
    data.add((time: now, value: percent(row)));
    if (data.length > 901) data.removeAt(0);
  }

  void togglePause() {
    paused = !paused;
    if (paused) {
      _stopLive();
    } else {
      _startLive();
    }
    notifyListeners();
  }

  void _stopLive() {
    _retry?.cancel();
    unawaited(_live?.cancel());
    _live = null;
  }

  void _startLive() {
    if (_closed || paused || !online || _client == null || _live != null) {
      return;
    }
    _live = _client!
        .check(CheckRequest(live: true))
        .listen(
          (row) {
            if (_closed || paused) return;
            liveError = null;
            addReading(row);
            notifyListeners();
          },
          onError: (Object error) {
            _lostLive();
          },
          onDone: _lostLive,
          cancelOnError: true,
        );
  }

  void _lostLive() {
    _live = null;
    if (_closed || paused || !online) return;
    liveError = 'Нет новых замеров. Повторяем подключение…';
    _retry = Timer(const Duration(seconds: 3), _startLive);
    notifyListeners();
  }

  Future<void> connect() async {
    while (!_closed) {
      try {
        await _start();
        await _watch();
      } catch (_) {
        if (_closed) return;
        connectionError = 'Нет связи с ядром Doctor. Повторяем подключение…';
      }
      online = false;
      _stopLive();
      if (_closed) return;
      notifyListeners();
      await Future<void>.delayed(const Duration(seconds: 2));
    }
  }

  Future<void> _start() async {
    if (_process != null) return;
    final process = await Process.start(executable, ['desktop']);
    if (_closed) {
      process.kill();
      return;
    }
    _process = process;
    unawaited(process.stderr.drain<void>());
    unawaited(
      process.exitCode.then((_) {
        if (_process != process) return;
        _process = null;
        _client = null;
        unawaited(_channel?.terminate());
        _channel = null;
      }),
    );
    try {
      final path = await process.stdout
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .first
          .timeout(const Duration(seconds: 6));
      if (!path.startsWith('/') || _closed || _process != process) {
        throw StateError('Нет адреса');
      }
      final socket = InternetAddress(path, type: InternetAddressType.unix);
      _channel = ClientChannel(
        socket,
        port: 0,
        options: const ChannelOptions(
          credentials: ChannelCredentials.insecure(),
        ),
      );
      _client = DesktopClient(_channel!);
    } catch (_) {
      process.kill();
      rethrow;
    }
  }

  Future<void> _watch() async {
    final stream = _client!.watch(cursor.deepCopy());
    await for (final event in stream) {
      if (_closed) return;
      if (event.phase == Event_Phase.READY) {
        online = true;
        connectionError = null;
        if (last == null && !checking) {
          unawaited(run());
        } else {
          _startLive();
        }
      }
      accept(event);
    }
  }

  void accept(Event event) {
    cursor.instance = event.instance;
    cursor.after = event.sequence;
    if (event.phase != Event_Phase.READY) {
      if (event.hasReading() &&
          event.reading.id == event.target &&
          !event.replayed) {
        rows[event.reading.id] = event.reading;
      }
      events.insert(0, event);
      if (events.length > 256) events.removeLast();
      revision++;
    }
    notifyListeners();
  }

  Future<void> run([String target = '']) async {
    if (!online || checking || _closed) return;
    checking = true;
    problem = null;
    if (target.isEmpty) rows.clear();
    notifyListeners();
    try {
      await for (final row in _client!.check(CheckRequest(target: target))) {
        if (_closed) return;
        rows[row.id] = row;
        notifyListeners();
      }
      last = DateTime.now();
    } catch (_) {
      problem = 'Не все результаты получены. Повторите проверку.';
    } finally {
      checking = false;
      _startLive();
      if (!_closed) notifyListeners();
    }
  }

  @override
  void dispose() {
    _closed = true;
    _stopLive();
    unawaited(_channel?.terminate());
    unawaited(_process?.stdin.close());
    super.dispose();
  }
}
