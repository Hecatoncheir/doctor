import 'package:doctor_desktop/generated/desktop.pb.dart' as pb;
import 'package:doctor_desktop/main.dart';
import 'package:doctor_desktop/session.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  for (final width in [1280.0, 796.0]) {
    testWidgets('Проверки и события при ширине $width', (tester) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = Size(width, 840);
      addTearDown(tester.view.reset);
      final session = DoctorSession()..online = true;
      session.rows['storage.space'] = pb.Reading(
        id: 'storage.space',
        name: 'Системный раздел',
        status: 'WARN',
        message: 'Свободно 8 %',
        usedPercent: 92,
      );
      await tester.pumpWidget(DoctorApp(session: session));
      await tester.pumpAndSettle();
      expect(find.text('Требуют внимания · 1'), findsOneWidget);
      await tester.scrollUntilVisible(
        find.text('Системный раздел'),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('Системный раздел'));
      await tester.pumpAndSettle();
      expect(find.text('Повторить'), findsOneWidget);
      session.accept(
        pb.Event(
          tool: 'doctor_plan',
          operation: 'plan-one',
          planId: 'plan-one',
          phase: pb.Event_Phase.AWAITING,
          target: 'settings all',
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Повторить'), findsOneWidget);
      await tester.tap(find.byIcon(Icons.terminal_rounded));
      await tester.pumpAndSettle();
      expect(find.textContaining('Ожидает решения'), findsOneWidget);
      for (var i = 0; i < 3; i++) {
        await tester.tap(find.textContaining('Ожидает решения').first);
        await tester.pumpAndSettle();
        expect(
          find.textContaining('Событие №'),
          i.isEven ? findsOneWidget : findsNothing,
        );
      }
      session.accept(
        pb.Event(
          tool: 'doctor_check',
          operation: 'check-two',
          replayed: true,
          phase: pb.Event_Phase.STARTED,
        ),
      );
      await tester.pumpAndSettle();
      expect(find.textContaining('Событие №'), findsOneWidget);
      await tester.tap(find.byTooltip('Сменить тему'));
      await tester.pumpAndSettle();
      expect(find.textContaining('doctor_plan'), findsWidgets);
    });
  }
}
