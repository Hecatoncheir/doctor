import 'dart:async';

import 'package:doctor_desktop/generated/desktop.pb.dart' as pb;
import 'package:doctor_desktop/main.dart';
import 'package:doctor_desktop/session.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

class _Session extends DoctorSession {
  final stream = StreamController<pb.Reading>();
  late pb.CheckRequest request;

  @override
  Stream<pb.Reading> check(pb.CheckRequest request) {
    this.request = request;
    return stream.stream;
  }
}

pb.Reading reading(String id, String status, [String message = '']) =>
    pb.Reading(
      id: id,
      name: id,
      groupName: id.split('.').first,
      status: status,
      message: message,
    );

void main() {
  for (final group in [false, true]) {
    testWidgets('Локальный прогресс и панель результата, категория = $group', (
      tester,
    ) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = const Size(1400, 900);
      addTearDown(tester.view.reset);
      final session = _Session()..online = true;
      addTearDown(session.dispose);
      final other = reading('GPU.1', 'WARN', 'Замер видеокарты');
      session.rows[other.id] = other;
      session.rows['CPU.1'] = reading('CPU.1', 'INFO', 'Старый замер');
      session.rows['CPU.2'] = reading('CPU.2', 'PASS');
      await tester.pumpWidget(DoctorApp(session: session));
      await tester.tap(find.byIcon(Icons.fact_check_outlined));
      await tester.pumpAndSettle();
      await tester.tap(find.text('GPU'));
      await tester.pumpAndSettle();
      final gpu = find.byKey(const ValueKey('check/GPU.1'));
      final cpu = find.byKey(const ValueKey('check/CPU.1'));
      final header = find.byKey(const ValueKey('group/CPU'));
      final progress = find.byType(LinearProgressIndicator);
      expect(find.text('Повторить'), findsNothing);
      await tester.tap(gpu);
      await tester.pumpAndSettle();
      expect(find.text('Замер видеокарты'), findsOneWidget);
      await tester.tap(gpu);
      await tester.pumpAndSettle();
      expect(find.text('Замер видеокарты'), findsNothing);
      if (!group) {
        await tester.tap(find.text('CPU'));
        await tester.pumpAndSettle();
      }
      await tester.tap(group ? gpu : cpu);
      await tester.pumpAndSettle();
      final topic = group ? 'Замер видеокарты' : 'Старый замер';
      final before = tester.getRect(find.byType(TextField));
      final title = tester.widget(find.text('Проверки').last);
      await tester.tap(
        find.descendant(
          of: group ? header : cpu,
          matching: find.byType(IconButton),
        ),
      );
      await tester.pump();
      expect(session.request.group, group);
      expect(session.request.target, 'CPU.1');
      expect(cpu, findsOneWidget);
      expect(gpu, findsOneWidget);
      final sibling = tester.widget(
        find.descendant(of: gpu, matching: find.byType(ListTile)),
      );
      final y = tester.getTopLeft(gpu).dy;
      session.stream.add(reading('CPU.1', 'RUN'));
      if (group) session.stream.add(reading('CPU.2', 'WAIT'));
      await tester.pump();
      expect(tester.widget(find.text('Проверки').last), same(title));
      expect(
        tester.widget(
          find.descendant(of: gpu, matching: find.byType(ListTile)),
        ),
        same(sibling),
      );
      expect(tester.getRect(find.byType(TextField)), before);
      expect(tester.getTopLeft(gpu).dy, y);
      expect(progress, findsNWidgets(2));
      expect(find.descendant(of: header, matching: progress), findsOneWidget);
      expect(find.descendant(of: cpu, matching: progress), findsOneWidget);
      expect(find.text(topic), findsOneWidget);
      expect(
        tester
            .widget<OutlinedButton>(
              find.widgetWithText(OutlinedButton, 'Повторить'),
            )
            .onPressed,
        isNull,
      );
      session.stream.add(reading('CPU.1', 'PASS', 'Новый замер'));
      if (group) session.stream.add(reading('CPU.2', 'RUN'));
      await tester.pump();
      expect(find.descendant(of: cpu, matching: progress), findsNothing);
      expect(progress, group ? findsNWidgets(2) : findsNothing);
      if (group) session.stream.add(reading('CPU.2', 'INFO'));
      unawaited(session.stream.close());
      await tester.pumpAndSettle();
      expect(session.rows['GPU.1'], same(other));
      expect(session.rows['CPU.1']!.message, 'Новый замер');
      expect(find.text(group ? topic : 'Новый замер'), findsOneWidget);
      expect(progress, findsNothing);
      expect(gpu, findsOneWidget);
      expect(cpu, findsNothing);
      expect(
        tester
            .widget<OutlinedButton>(
              find.widgetWithText(OutlinedButton, 'Повторить'),
            )
            .onPressed,
        isNotNull,
      );
    });
  }
}
