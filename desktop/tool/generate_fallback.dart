import 'dart:convert';
import 'dart:io';

// Начальный экран доступен до подключения к ядру.
void main() {
  final source = File('internal/presentation/languages/ru.json');
  final words = jsonDecode(source.readAsStringSync())['messages'] as Map;
  final fallback = {
    for (final String key in words.keys)
      if (key.startsWith('desktop.'))
        key.substring('desktop.'.length): words[key],
  };
  final json = const JsonEncoder.withIndent('  ').convert(fallback);
  File('desktop/lib/generated/fallback.dart').writeAsStringSync(
    '// Файл создан скриптом desktop/generate.sh.\nconst fallback = ${json.replaceAll(r"$", r"\$")};\n',
  );
}
