part of 'main.dart';

class _Words extends InheritedWidget {
  const _Words(this.settings, {required super.child});
  final pb.AppearanceSettings settings;
  @override
  bool updateShouldNotify(_Words old) => !identical(settings, old.settings);
}

extension _Translations on BuildContext {
  String t(String key) =>
      dependOnInheritedWidgetOfExactType<_Words>()?.settings.messages[key] ??
      fallback[key] ??
      key;
}

class AppearancePage extends StatelessWidget {
  const AppearancePage(this.session, {super.key});
  final DoctorSession session;

  @override
  Widget build(BuildContext context) {
    final a = session.appearance.value;
    return ListView(
      children: [
        Text(context.t('appearance'), style: heading.copyWith(fontSize: 23)),
        const SizedBox(height: 18),
        Panel(
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              option(
                context,
                Icons.translate_rounded,
                'language',
                a.languages,
                a.language,
                (id) => session.configure(language: id),
              ),
              const Divider(height: 34),
              option(
                context,
                Icons.palette_outlined,
                'theme',
                a.themes,
                a.theme,
                (id) => session.configure(theme: id),
              ),
              const Divider(height: 34),
              option(
                context,
                Icons.brightness_6_outlined,
                'mode',
                {
                  for (final mode in ['system', 'light', 'dark'])
                    mode: context.t(mode),
                },
                a.mode,
                (id) => session.configure(mode: id),
              ),
            ],
          ),
          padding: 22,
        ),
        if (session.saving) const LinearProgressIndicator(),
        for (final message in [
          if (session.settingsError case final error?) context.t(error),
          ...a.warnings,
        ])
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: Text(
              message,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          ),
      ],
    );
  }

  Widget option(
    BuildContext context,
    IconData icon,
    String name,
    Map<String, String> values,
    String current,
    ValueChanged<String> change,
  ) {
    final c = Theme.of(context).colorScheme;
    final ids = values.keys.toList();
    if (name != 'mode') ids.sort();
    final description = Row(
      children: [
        Icon(icon, color: c.primary),
        const SizedBox(width: 16),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(context.t(name), style: heading.copyWith(fontSize: 18)),
              const SizedBox(height: 4),
              Text(
                context.t('${name}Hint'),
                style: TextStyle(color: c.onSurfaceVariant),
              ),
            ],
          ),
        ),
      ],
    );
    final picker = DropdownButtonFormField<String>(
      key: ValueKey('$name/$current'),
      initialValue: current,
      isExpanded: true,
      decoration: InputDecoration(
        isDense: true,
        border: OutlineInputBorder(borderRadius: BorderRadius.circular(11)),
      ),
      items: [
        for (final id in ids)
          DropdownMenuItem(
            value: id,
            child: Text(values[id]!, overflow: TextOverflow.ellipsis),
          ),
      ],
      onChanged: !session.online || session.saving
          ? null
          : (id) {
              if (id != null && id != current) change(id);
            },
    );
    return LayoutBuilder(
      builder: (_, box) => box.maxWidth < 680
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [description, const SizedBox(height: 14), picker],
            )
          : Row(
              children: [
                Expanded(child: description),
                const SizedBox(width: 24),
                SizedBox(width: 230, child: picker),
              ],
            ),
    );
  }
}
