import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:grpc/grpc.dart';
import 'package:grpc/service_api.dart' as api;
import 'package:http2/transport.dart';

import 'generated/desktop.pbgrpc.dart';
import 'generated/fallback.dart';

typedef Sample = ({int time, double? value});

bool isPending(Reading row) => row.status == 'RUN' || row.status == 'WAIT';

// Пока идёт выборочный запуск, основной отчёт остаётся доступен без изменений.
class CheckSelection extends ChangeNotifier {
  CheckSelection(this.group, this.id);

  final String group;
  final String? id;
  final results = <String, Reading>{};

  bool includes(Reading row) =>
      id == null ? row.groupName == group : row.id == id;

  Reading current(Reading row) => results[row.id] ?? row;

  void update(Reading row) {
    results[row.id] = row;
    notifyListeners();
  }
}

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
          .resolve(Platform.isWindows ? 'doctor.exe' : 'doctor')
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
    return [
      text('prompt.connect'),
      text('prompt.command'),
      config,
      '',
      text('prompt.config'),
      '',
      text('prompt.verify'),
    ].join('\n');
  }

  final appearance = ValueNotifier(
    AppearanceSettings(
      language: 'ru',
      theme: 'doctor',
      mode: 'system',
      languages: {'ru': 'Русский'}.entries,
      themes: {'doctor': 'Doctor'}.entries,
    ),
  );
  String _owner = '';
  bool saving = false;
  String? settingsError;

  String text(String key) =>
      appearance.value.messages[key] ?? fallback[key] ?? key;

  Future<void> configure({
    String? language,
    String? theme,
    String? mode,
  }) async {
    if (_closed || saving || _client == null) return;
    final writing = language != null || theme != null || mode != null;
    saving = true;
    settingsError = null;
    notifyListeners();
    try {
      final result = await _client!.appearance(
        AppearanceRequest(
          language: language,
          theme: theme,
          mode: mode,
          owner: writing ? _owner : null,
        ),
        options: CallOptions(timeout: const Duration(seconds: 5)),
      );
      if (_closed) return;
      final changed = result.language != appearance.value.language;
      appearance.value = result;
      if (changed && online) {
        _stopLive();
        liveRows.clear();
        if (checking) {
          _refreshAfterRun = true;
        } else {
          unawaited(run());
        }
      }
    } catch (_) {
      settingsError = writing ? 'saveError' : 'loadError';
    } finally {
      saving = false;
      if (!_closed) notifyListeners();
    }
  }

  bool _refreshAfterRun = false;

  final rows = <String, Reading>{};
  final events = <Event>[];
  final cursor = Cursor();
  Process? _process;
  api.ClientChannel? _channel;
  DesktopClient? _client;
  bool _closed = false;
  bool online = false;
  bool checking = false;
  final diagnostics = ValueNotifier<int>(0);
  CheckSelection? selection;
  bool get checkingAll => checking && selection == null;
  String? problem;
  String? connectionError;
  DateTime? last;
  int revision = 0;

  final liveUpdates = ValueNotifier<int>(0);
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
            liveUpdates.value++;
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
    liveError = 'liveError';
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
        connectionError = 'connectionError';
      }
      online = false;
      _interruptPending();
      _stopLive();
      if (_closed) return;
      notifyListeners();
      await Future<void>.delayed(const Duration(seconds: 2));
    }
  }

  Future<void> _start() async {
    if (_process != null) return;
    final stdio =
        Platform.isWindows ||
        Platform.environment['DOCTOR_DESKTOP_STDIO'] == '1';
    final process = await Process.start(executable, [
      'desktop',
      if (stdio) '--stdio',
    ]);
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
      _channel = stdio ? _stdioChannel(process) : await _socketChannel(process);
      _client = DesktopClient(_channel!);
    } catch (_) {
      process.kill();
      rethrow;
    }
  }

  static const _options = ChannelOptions(
    credentials: ChannelCredentials.insecure(),
  );

  api.ClientChannel _stdioChannel(Process process) {
    final random = Random.secure();
    _owner = base64Url.encode(List.generate(24, (_) => random.nextInt(256)));
    process.stdin.add(ascii.encode(_owner));
    return ClientTransportConnectorChannel(
      _ChildTransport(process),
      options: _options,
    );
  }

  Future<api.ClientChannel> _socketChannel(Process process) async {
    final hello = await process.stdout
        .transform(utf8.decoder)
        .transform(const LineSplitter())
        .take(2)
        .toList()
        .timeout(const Duration(seconds: 6));
    if (hello.length != 2 ||
        !hello.first.startsWith('/') ||
        _closed ||
        _process != process) {
      throw StateError('Нет адреса');
    }
    _owner = hello[1];
    final socket = InternetAddress(hello.first, type: InternetAddressType.unix);
    return ClientChannel(socket, port: 0, options: _options);
  }

  Future<void> _watch() async {
    final stream = _client!.watch(cursor.deepCopy());
    await for (final event in stream) {
      if (_closed) return;
      if (event.phase == Event_Phase.READY) {
        await configure();
        if (_closed) return;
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

  Reading _interrupted(Reading row) => Reading(
    id: row.id,
    name: row.name,
    groupName: row.groupName,
    status: 'ERROR',
    message: text('interrupted'),
  );

  void _interruptPending([Event? end]) {
    for (final step in events) {
      if (!step.hasReading() || !isPending(step.reading)) continue;
      if (end != null && !_sameOperation(step, end)) continue;
      final row = step.reading;
      final stopped = _interrupted(row);
      if (identical(rows[row.id], row)) rows[row.id] = stopped;
      step.reading = stopped;
      step.status = stopped.status;
    }
  }

  bool _sameOperation(Event a, Event b) =>
      a.operation == b.operation &&
      a.session == b.session &&
      a.instance == b.instance;

  void accept(Event event) {
    cursor.instance = event.instance;
    cursor.after = event.sequence;
    if (event.phase != Event_Phase.READY) {
      if (event.phase == Event_Phase.GAP) {
        _interruptPending();
      } else if (event.phase == Event_Phase.CANCELLED ||
          event.phase == Event_Phase.FAILED ||
          event.phase == Event_Phase.COMPLETED) {
        _interruptPending(event);
      }
      if (event.hasReading() &&
          event.reading.id == event.target &&
          !event.replayed) {
        rows[event.reading.id] = event.reading;
      }
      if (event.hasReading()) {
        events.removeWhere(
          (old) =>
              _sameOperation(old, event) &&
              old.target == event.target &&
              old.hasReading() &&
              isPending(old.reading),
        );
      }
      events.insert(0, event);
      if (events.length > 256) events.removeLast();
      revision++;
      if (!event.replayed &&
          event.tool == 'doctor_apply' &&
          event.phase == Event_Phase.COMPLETED &&
          event.target.startsWith('settings ')) {
        unawaited(configure());
      }
    }
    notifyListeners();
  }

  Future<void> run([String target = '']) => _run(CheckRequest(target: target));

  Future<void> runGroup(String member) =>
      _run(CheckRequest(target: member, group: true));

  @protected
  Stream<Reading> check(CheckRequest request) => _client!.check(request);

  Future<void> _run(CheckRequest request) async {
    if (!online || checking || _closed) return;
    checking = true;
    final clearError = problem != null;
    problem = null;
    final target = request.target;
    final batch = selection = target.isEmpty
        ? null
        : CheckSelection(
            rows[target]?.groupName ?? '',
            request.group ? null : target,
          );
    final received = batch?.results ?? <String, Reading>{};
    diagnostics.value++;
    if (clearError) notifyListeners();
    try {
      await for (final row in check(request)) {
        if (_closed) return;
        if (batch != null) {
          batch.update(row);
          continue;
        }
        received[row.id] = row;
        rows[row.id] = row;
        diagnostics.value++;
      }
      if (request.target.isEmpty) {
        rows.removeWhere((id, _) => !received.containsKey(id));
      }
      last = DateTime.now();
    } catch (_) {
      problem = 'problem';
    } finally {
      if (batch != null) rows.addAll(batch.results);
      for (final row in received.values.where(isPending)) {
        if (identical(rows[row.id], row)) rows[row.id] = _interrupted(row);
      }
      selection = null;
      batch?.dispose();
      checking = false;
      if (_refreshAfterRun) {
        _refreshAfterRun = false;
        unawaited(run());
      } else {
        _startLive();
      }
      if (!_closed) {
        diagnostics.value++;
        if (problem != null || batch == null) notifyListeners();
      }
    }
  }

  @override
  void dispose() {
    _closed = true;
    appearance.dispose();
    diagnostics.dispose();
    liveUpdates.dispose();
    _stopLive();
    unawaited(_channel?.terminate());
    if (_channel is! ClientTransportConnectorChannel) {
      unawaited(_process?.stdin.close());
    }
    super.dispose();
  }
}

class _ChildTransport implements ClientTransportConnector {
  _ChildTransport(this.process);
  final Process process;

  @override
  String get authority => 'localhost';

  @override
  Future<ClientTransportConnection> connect() async =>
      ClientTransportConnection.viaStreams(process.stdout, process.stdin);

  @override
  Future<int> get done => process.exitCode;

  @override
  void shutdown() {
    process.kill();
  }
}
