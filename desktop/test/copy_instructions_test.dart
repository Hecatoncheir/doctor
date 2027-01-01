import 'dart:convert';

import 'package:doctor_desktop/generated/desktop.pb.dart' as pb;
import 'package:doctor_desktop/main.dart';
import 'package:doctor_desktop/session.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

class _Session extends DoctorSession {
  @override
  String get executable => '/opt/Моя сборка "Doctor"/doctor';
}

void main() {
  const button = 'Скопировать инструкцию для ИИ';
  for (final width in [620.0, 860.0, 1280.0]) {
    testWidgets('Копирование инструкции MCP при ширине $width', (tester) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = Size(width, 620);
      addTearDown(tester.view.reset);
      final session = _Session();
      if (width > 620) {
        session.accept(
          pb.Event(
            tool: 'doctor_plan',
            operation: 'private-id',
            target: 'private-target',
            phase: pb.Event_Phase.AWAITING,
          ),
        );
      }
      final writes = <String>[];
      tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
        SystemChannels.platform,
        (call) async {
          if (call.method == 'Clipboard.setData') {
            writes.add(call.arguments['text'] as String);
          }
          return null;
        },
      );
      await tester.pumpWidget(DoctorApp(session: session));
      expect(find.byTooltip(button), findsNothing);
      await tester.tap(find.byIcon(Icons.terminal_rounded));
      await tester.pumpAndSettle();
      expect(writes, isEmpty);
      final copy = find.byIcon(Icons.copy_rounded);
      final run = find.byIcon(Icons.play_arrow_rounded);
      expect(
        find.ancestor(of: copy, matching: find.byType(IconButton)),
        findsOneWidget,
      );
      expect(
        find.ancestor(
          of: run,
          matching: find.byWidgetPredicate((w) => w is FilledButton),
        ),
        findsOneWidget,
      );
      expect(tester.getCenter(copy).dx, lessThan(tester.getCenter(run).dx));
      await tester.tap(find.byTooltip(button));
      await tester.pumpAndSettle();
      final prompt = writes.single;
      final config = jsonDecode(
        const LineSplitter()
            .convert(prompt)
            .singleWhere((s) => s.startsWith('{')),
      );
      expect(config, {
        'command': session.executable,
        'args': ['mcp'],
      });
      expect(prompt, contains('[mcp_servers.doctor]'));
      expect(prompt, contains('doctor_list'));
      expect(prompt, isNot(contains('private-')));
      expect(find.textContaining('Инструкция скопирована'), findsOneWidget);
    });
  }

  testWidgets('Вручную копируем текст при недоступном буфере обмена', (
    tester,
  ) async {
    final session = _Session();
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') {
          throw PlatformException(code: 'unavailable');
        }
        return null;
      },
    );
    await tester.pumpWidget(DoctorApp(session: session));
    await tester.tap(find.byIcon(Icons.terminal_rounded));
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip(button));
    await tester.pumpAndSettle();
    expect(find.text(session.mcpInstructions), findsOneWidget);
    expect(find.textContaining('Инструкция скопирована'), findsNothing);
    await tester.tap(find.text('Закрыть'));
    await tester.pumpAndSettle();
    expect(find.byType(AlertDialog), findsNothing);
  });
}
