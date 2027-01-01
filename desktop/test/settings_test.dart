import 'dart:convert';
import 'dart:io';

import 'package:doctor_desktop/generated/fallback.dart';
import 'package:doctor_desktop/main.dart';
import 'package:doctor_desktop/session.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:protobuf/protobuf.dart';

Map<String, String> words(String lang) {
  final data = jsonDecode(
    File('../internal/presentation/languages/$lang.json').readAsStringSync(),
  );
  final messages = Map<String, String>.from(data['messages']);
  return {
    for (final entry in messages.entries)
      if (entry.key.startsWith('desktop.'))
        entry.key.substring('desktop.'.length): entry.value,
  };
}

class _SettingsSession extends DoctorSession {
  _SettingsSession() {
    online = true;
    appearance.value.languages['en'] = 'English';
    appearance.value.themes['gruvbox'] = 'Gruvbox';
  }

  @override
  Future<void> configure({
    String? language,
    String? theme,
    String? mode,
  }) async {
    final next = appearance.value.deepCopy();
    if (language != null) {
      next.language = language;
      next.messages.addAll(words(language));
    }
    if (theme != null) {
      next.theme = theme;
      final data = jsonDecode(
        File('../internal/presentation/themes/$theme.json').readAsStringSync(),
      );
      next.colors.addAll(Map<String, String>.from(data['colors']));
    }
    if (mode != null) next.mode = mode;
    appearance.value = next;
    notifyListeners();
  }
}

void main() {
  test('Встроенные словари интерфейса полны и синхронизированы', () {
    expect(fallback, words('ru'));
    expect(words('en').keys, unorderedEquals(fallback.keys));
  });
  for (final width in [620.0, 1280.0]) {
    testWidgets(
      'Язык, инструкция и палитра на экране настроек при ширине $width',
      (tester) async {
        tester.view.devicePixelRatio = 1;
        tester.view.physicalSize = Size(width, 860);
        addTearDown(tester.view.reset);
        final s = _SettingsSession();
        await tester.pumpWidget(DoctorApp(session: s));
        await tester.pumpAndSettle();
        await tester.tap(find.byIcon(Icons.settings_outlined));
        await tester.pumpAndSettle();
        Future<void> select(String key, String choice) async {
          await tester.tap(find.byKey(ValueKey(key)));
          await tester.pumpAndSettle();
          await tester.tap(find.text(choice).last);
          await tester.pumpAndSettle();
        }

        await select('language/ru', 'English');
        expect(find.text('Language and appearance'), findsOneWidget);
        expect(s.mcpInstructions, startsWith('Connect'));
        expect(s.mcpInstructions, contains('doctor_list'));
        expect(s.mcpInstructions, isNot(matches(RegExp('[А-Яа-я]'))));
        await select('theme/doctor', 'Gruvbox');
        await select('mode/system', 'Dark');
        final theme = Theme.of(tester.element(find.byType(AppearancePage)));
        expect(theme.colorScheme.primary, const Color(0xfffabd2f));
        expect(theme.brightness, Brightness.dark);
        await tester.tap(find.byIcon(Icons.terminal_rounded));
        await tester.pumpAndSettle();
        expect(find.byTooltip('Copy instructions for AI'), findsOneWidget);
        expect(find.text(width < 740 ? 'Run' : 'Run checks'), findsOneWidget);
        await tester.tap(find.byIcon(Icons.settings_outlined));
        await tester.pumpAndSettle();
        await select('language/en', 'Русский');
        expect(s.mcpInstructions, startsWith('Подключи'));
      },
    );
  }
}
