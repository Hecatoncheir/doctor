import 'package:doctor_desktop/generated/desktop.pb.dart' as pb;
import 'package:doctor_desktop/main.dart';
import 'package:doctor_desktop/session.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

class _RunSession extends DoctorSession {
  String? target;
  bool group = false;
  @override
  Future<void> runGroup(String member) async {
    group = true;
    target = member;
    last = DateTime.now();
    notifyListeners();
  }

  @override
  Future<void> run([String id = '']) async {
    group = false;
    target = id;
    last = DateTime.now();
    notifyListeners();
  }
}

void main() {
  test('Отмена вызова MCP останавливает только его индикаторы', () {
    final s = DoctorSession();
    for (final id in ['a', 'b']) {
      s.accept(
        pb.Event(
          operation: id,
          target: id,
          phase: pb.Event_Phase.PROGRESS,
          reading: pb.Reading(id: id, status: 'RUN'),
        ),
      );
    }
    s.accept(pb.Event(operation: 'a', phase: pb.Event_Phase.CANCELLED));
    expect(s.rows['a']!.status, 'ERROR');
    expect(s.rows['b']!.status, 'RUN');
  });

  for (final width in [620.0, 1280.0]) {
    testWidgets('Состояния проверок и сворачивание групп при ширине $width', (
      tester,
    ) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = Size(width, 840);
      addTearDown(tester.view.reset);
      final s = _RunSession()..online = true;
      void report(String id, String status) {
        s.accept(
          pb.Event(
            tool: 'doctor_check',
            phase: pb.Event_Phase.PROGRESS,
            operation: 'batch',
            target: id,
            reading: pb.Reading(
              id: id,
              name: id,
              status: status,
              groupName: id.startsWith('gpu') ? 'GPU' : 'CPU',
            ),
          ),
        );
      }

      s.rows['gpu.1'] = pb.Reading(
        id: 'gpu.1',
        name: 'GPU 1',
        status: 'INFO',
        groupName: 'GPU',
      );
      report('cpu.1', 'RUN');
      report('cpu.2', 'WAIT');
      report('cpu.3', 'MANUAL');
      report('cpu.4', 'SKIP');
      await tester.pumpWidget(DoctorApp(session: s));
      await tester.tap(find.byIcon(Icons.fact_check_outlined));
      await tester.pump();
      expect(find.text('0/2'), findsOneWidget);
      expect(find.byType(CircularProgressIndicator), findsWidgets);
      final first = find.byKey(const ValueKey('check/cpu.1'));
      final second = find.byKey(const ValueKey('check/cpu.2'));
      expect(first, findsOneWidget);
      expect(find.text('GPU'), findsNothing);
      expect(find.byKey(const ValueKey('check/cpu.3')), findsNothing);
      expect(find.byKey(const ValueKey('check/cpu.4')), findsNothing);
      expect(
        tester.getTopLeft(first).dy -
            tester.getBottomLeft(find.byType(CheckGroup).first).dy,
        8,
      );
      expect(tester.getTopLeft(second).dy - tester.getBottomLeft(first).dy, 8);
      expect(find.byIcon(Icons.block_rounded), findsNothing);
      expect(find.byIcon(Icons.circle_outlined), findsOneWidget);
      final field = tester.widget<TextField>(find.byType(TextField));
      final border = field.decoration!.border! as OutlineInputBorder;
      expect(border.borderRadius, BorderRadius.circular(12));
      report('cpu.1', 'PASS');
      report('cpu.2', 'RUN');
      report('gpu.1', 'RUN');
      await tester.pump();
      expect(find.text('1/2'), findsOneWidget);
      expect(find.byType(CheckGroup), findsNWidgets(2));
      report('cpu.2', 'WARN');
      await tester.pump();
      expect(find.text('CPU'), findsNothing);
      expect(find.byKey(const ValueKey('check/gpu.1')), findsOneWidget);
      report('gpu.1', 'INFO');
      await tester.pumpAndSettle();
      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.text('3/3'), findsOneWidget);
      expect(first, findsNothing);
      final headers = find.byType(CheckGroup);
      final gap =
          tester.getTopLeft(headers.last).dy -
          tester.getBottomLeft(headers.first).dy;
      expect(gap, 8);
      expect(s.events.length, 5);
      await tester.tap(find.text('CPU'));
      await tester.pumpAndSettle();
      expect(find.byIcon(Icons.block_rounded), findsOneWidget);
      expect(find.byIcon(Icons.check_circle_outline_rounded), findsOneWidget);
      await tester.tap(find.byTooltip('Запустить категорию').first);
      await tester.pumpAndSettle();
      expect(s.group, isTrue);
      expect(s.target, 'cpu.1');
      expect(first, findsNothing);
      await tester.enterText(find.byType(TextField), 'SKIP');
      await tester.pumpAndSettle();
      final fourth = find.byKey(const ValueKey('check/cpu.4'));
      expect(fourth, findsOneWidget);
      await tester.tap(
        find.descendant(of: fourth, matching: find.byType(IconButton)),
      );
      await tester.pumpAndSettle();
      expect(s.group, isFalse);
      expect(s.target, 'cpu.4');
      expect(fourth, findsNothing);
      expect(find.byKey(const ValueKey('check/cpu.2')), findsNothing);
    });
  }
}
