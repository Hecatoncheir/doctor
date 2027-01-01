import 'package:doctor_desktop/generated/desktop.pb.dart' as pb;
import 'package:doctor_desktop/main.dart';
import 'package:doctor_desktop/session.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  for (final width in [796.0, 1280.0]) {
    testWidgets(
      'Переходы по вызовам, ручная навигация и повтор событий при ширине $width',
      (tester) async {
        tester.view.devicePixelRatio = 1;
        tester.view.physicalSize = Size(width, 840);
        addTearDown(tester.view.reset);
        final s = DoctorSession()..online = true;
        for (var i = 0; i < 32; i++) {
          s.rows['cpu.$i'] = pb.Reading(
            id: 'cpu.$i',
            name: 'CPU $i',
            status: 'PASS',
          );
        }
        await tester.pumpWidget(DoctorApp(session: s));
        await tester.pumpAndSettle();
        void start(String tool, {String target = '', bool replay = false}) =>
            s.accept(
              pb.Event(
                tool: tool,
                session: 'a',
                operation: tool,
                phase: pb.Event_Phase.STARTED,
                target: target,
                replayed: replay,
              ),
            );
        start('doctor_check', target: 'storage.space');
        await tester.pumpAndSettle();
        s.accept(
          pb.Event(
            tool: 'doctor_check',
            session: 'a',
            operation: 'doctor_check',
            phase: pb.Event_Phase.PROGRESS,
            target: 'storage.space',
            reading: pb.Reading(
              id: 'storage.space',
              name: 'Системный раздел',
              message: 'Замер MCP',
              status: 'PASS',
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(find.text('Замер MCP'), findsOneWidget);
        expect(find.text('Системный раздел'), findsWidgets);
        start('doctor_journal', replay: true);
        await tester.pumpAndSettle();
        expect(find.text('Замер MCP'), findsOneWidget);
        for (final tool in names.keys.where((v) => v != 'doctor_check')) {
          start(tool, target: tool == 'doctor_explain' ? 'storage.space' : '');
          await tester.pumpAndSettle();
          expect(
            find.byType(checkTools.contains(tool) ? Checks : Activity),
            findsOneWidget,
          );
          if (!checkTools.contains(tool)) {
            expect(find.textContaining('Событие №'), findsWidgets);
          }
        }
        await tester.tap(find.byIcon(Icons.grid_view_rounded));
        await tester.pumpAndSettle();
        s.accept(
          pb.Event(
            tool: 'doctor_apply',
            session: 'a',
            operation: 'doctor_apply',
            phase: pb.Event_Phase.CANCELLED,
          ),
        );
        await tester.pumpAndSettle();
        expect(find.byType(Overview), findsOneWidget);
        await tester.tap(find.byTooltip('Отключить переходы по действиям MCP'));
        await tester.pumpAndSettle();
        start('doctor_plan');
        await tester.pumpAndSettle();
        expect(find.byType(Overview), findsOneWidget);
      },
    );
  }
}
