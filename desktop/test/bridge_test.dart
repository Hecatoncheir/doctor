import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:doctor_desktop/generated/desktop.pb.dart' as pb;
import 'package:doctor_desktop/session.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  final bin = Platform.environment['DOCTOR_BIN'];
  test(
    'Отдельные процессы desktop и mcp передают проверку в окно',
    () async {
      final session = DoctorSession();
      final ready = Completer<void>();
      final seen = Completer<void>();
      session.liveUpdates.addListener(() {
        if (!ready.isCompleted &&
            session.online &&
            session.last != null &&
            (session.samples["system.memory"]?.length ?? 0) >= 2) {
          ready.complete();
        }
      });
      session.addListener(() {
        if (!seen.isCompleted &&
            session.events.any(
              (e) =>
                  e.tool == 'doctor_check' &&
                  e.phase == pb.Event_Phase.COMPLETED,
            )) {
          seen.complete();
        }
      });
      unawaited(session.connect());
      addTearDown(session.dispose);
      await ready.future.timeout(
        const Duration(seconds: 45),
        onTimeout: () => fail(
          "Ядро ${session.online}, ошибка ${session.problem}, замеры ${session.samples.keys}",
        ),
      );
      expect(session.rows, isNotEmpty);
      final proc = await Process.start(bin!, ['mcp']);
      addTearDown(() async {
        await proc.stdin.close();
        await proc.exitCode;
      });
      final responses = StreamIterator(
        proc.stdout.transform(utf8.decoder).transform(const LineSplitter()),
      );
      void send(String method, Map<String, dynamic> params, [int? id]) =>
          proc.stdin.writeln(
            jsonEncode({
              'jsonrpc': '2.0',
              'method': method,
              'params': params,
              'id': ?id,
            }),
          );
      send('initialize', {
        'protocolVersion': '2025-06-18',
        'capabilities': {},
        'clientInfo': {'name': 'desktop-test', 'version': '1'},
      }, 1);
      expect(await responses.moveNext(), isTrue);
      send('notifications/initialized', {});
      send('tools/call', {
        'name': 'doctor_check',
        'arguments': {'target': 'system.memory'},
      }, 2);
      expect(await responses.moveNext(), isTrue);
      await seen.future.timeout(const Duration(seconds: 5));
      expect(session.events.map((e) => e.phase), [
        pb.Event_Phase.COMPLETED,
        pb.Event_Phase.PROGRESS,
        pb.Event_Phase.STARTED,
      ]);
      expect(session.events[2].target, 'system.memory');
      expect(session.events[1].reading.id, 'system.memory');
      expect(session.rows['system.memory'], same(session.events[1].reading));
      expect(session.events[1].target, 'system.memory');
      expect(session.events[1].status, isNotEmpty);
    },
    timeout: const Timeout(Duration(seconds: 75)),
    skip: bin == null || Platform.environment['DOCTOR_BRIDGE_TEST'] != '1',
  );
}
