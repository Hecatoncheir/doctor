import 'package:doctor_desktop/generated/desktop.pb.dart' as pb;
import 'package:doctor_desktop/main.dart';
import 'package:doctor_desktop/session.dart';
import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  test('В окне последних 15 минут пропуски отличаются от нулевых значений', () {
    final model = DoctorSession();
    for (final ms in [0, 2000, 900001]) {
      model.addReading(
        pb.Reading(
          id: 'cpu.usage',
          unixMs: Int64(ms),
          usedPercent: ms == 2000 ? null : 0,
        ),
      );
    }
    expect(model.samples['cpu.usage']!.map((s) => s.value), [null, 0]);
  });
  testWidgets("Изменение размера окна с заполненными карточками", (
    tester,
  ) async {
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final s = DoctorSession()..online = true;
    s.addReading(
      pb.Reading(
        id: "storage.space",
        usedPercent: 56,
        metrics: [pb.Metric(key: "available", value: 12345.6)],
      ),
    );
    await tester.pumpWidget(DoctorApp(session: s));
    for (final size in [
      const Size(440, 320),
      const Size(620, 500),
      const Size(1100, 720),
      const Size(1360, 860),
    ]) {
      tester.view.physicalSize = size;
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
    }
  });
  for (final width in [620.0, 1360.0]) {
    testWidgets('Мониторинг, интервал и пауза при ширине $width', (
      tester,
    ) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = Size(width, 860);
      addTearDown(tester.view.reset);
      final model = DoctorSession()..online = true;
      for (var i = 1; i <= 180; i++) {
        model.addReading(
          pb.Reading(
            id: 'cpu.usage',
            intervalSeconds: 2,
            usedPercent: i % 3 == 0 ? 90 : 10,
            unixMs: Int64(i * 2000),
          ),
        );
      }
      await tester.pumpWidget(DoctorApp(session: model));
      await tester.pumpAndSettle();
      await tester.tap(find.byIcon(Icons.monitor_heart_outlined));
      await tester.pumpAndSettle();
      expect(find.text('Загрузка процессора'), findsOneWidget);
      await tester.tap(find.text('15 мин'));
      await tester.pumpAndSettle();
      expect(
        tester
            .widgetList<Trend>(find.byType(Trend))
            .any((t) => t.minutes == 15),
        isTrue,
      );
      await tester.tap(find.text('Пауза'));
      await tester.pumpAndSettle();
      expect(model.paused, isTrue);
      await tester.tap(find.text('Продолжить'));
      await tester.pumpAndSettle();
      expect(model.paused, isFalse);
      await tester.tap(find.text('Видеокарта'));
      await tester.pumpAndSettle();
      expect(find.text('Загрузка видеокарты'), findsOneWidget);
    });
  }
}
