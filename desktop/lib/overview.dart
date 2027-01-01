part of 'main.dart';

class Overview extends StatelessWidget {
  const Overview(
    this.session, {
    required this.open,
    required this.agent,
    required this.monitor,
    super.key,
  });
  final DoctorSession session;
  final ValueChanged<String?> open;
  final VoidCallback agent;
  final ValueChanged<String> monitor;

  Widget banner(BuildContext context, int count) {
    final c = Theme.of(context).colorScheme;
    final dark = c.brightness == Brightness.dark;
    final bg = dark ? const Color(0xff050e20) : const Color(0xffdef4ff);
    final results = session.rows.values;
    final pending = results.where((r) => r.status == 'MANUAL').length;
    final total = results.length - pending;
    final n = total - results.where(isPending).length;
    final progress = session.checkingAll ? '$n/$total' : '$n';
    final title = session.checkingAll
        ? context.t('checking')
        : n == 0
        ? context.t('empty')
        : count > 0
        ? '${context.t("warnings")} · $count'
        : context.t('noWarnings');
    return ClipRRect(
      borderRadius: BorderRadius.circular(16),
      child: Stack(
        children: [
          Positioned.fill(child: ColoredBox(color: bg)),
          Positioned.fill(
            child: Image.asset(
              'assets/${dark ? "night" : "day"}.png',
              fit: BoxFit.fitHeight,
              alignment: Alignment.centerRight,
            ),
          ),
          Positioned.fill(
            child: DecoratedBox(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  colors: [bg, bg, bg.withValues(alpha: 0)],
                  stops: const [0, .38, .76],
                ),
              ),
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(26),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Icon(Icons.circle, color: c.primary, size: 9),
                    const SizedBox(width: 10),
                    Text(
                      session.checkingAll
                          ? context.t('scanning')
                          : session.last == null
                          ? context.t('localChecks')
                          : '${context.t("updated")} ${timeOf(session.last!)}',
                    ),
                  ],
                ),
                const SizedBox(height: 12),
                Text(
                  title,
                  style: heading.copyWith(
                    fontSize: MediaQuery.sizeOf(context).width < 1000 ? 26 : 35,
                  ),
                ),
                const SizedBox(height: 6),
                Text(
                  '${context.t("results")} · $progress      ${context.t("manual")} · $pending',
                ),
                const SizedBox(height: 17),
                OutlinedButton.icon(
                  onPressed: () => open(null),
                  icon: const Icon(Icons.arrow_forward, size: 17),
                  label: Text('${context.t("allChecks")} (${results.length})'),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = Theme.of(context).colorScheme;
    final warnings = session.rows.values.where(warning).toList();
    return ListView(
      children: [
        banner(context, warnings.length),
        const SizedBox(height: 20),
        Row(
          children: [
            Expanded(
              child: Text(
                context.t('resources'),
                style: heading.copyWith(fontSize: 22),
              ),
            ),
            TextButton(
              onPressed: () => monitor('cpu.usage'),
              child: Text('${context.t("monitor")}  →'),
            ),
          ],
        ),
        const SizedBox(height: 12),
        ResourceCards(session, monitor),
        const SizedBox(height: 22),
        Panel(
          Column(
            children: [
              ListTile(
                contentPadding: const EdgeInsets.symmetric(horizontal: 12),
                onTap: agent,
                leading: Icon(Icons.terminal, color: c.primary),
                title: Text(context.t('agent')),
                subtitle: Text(
                  session.events.isEmpty
                      ? context.t('awaitAgent')
                      : context.t('latest'),
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
                trailing: const Icon(Icons.chevron_right),
              ),
              for (final group in groupEvents(session.events).take(3))
                ListTile(
                  onTap: agent,
                  leading: Text(eventTime(group.first), style: mono),
                  title: Text(
                    eventText(context, group.first),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                  ),
                  trailing: Icon(Icons.chevron_right),
                ),
            ],
          ),
          padding: 12,
        ),
        if (warnings.isNotEmpty) ...[
          const SizedBox(height: 20),
          Text(context.t('warnings'), style: heading.copyWith(fontSize: 22)),
          const SizedBox(height: 12),
          Panel(
            Column(
              children: [
                for (final row in warnings)
                  ListTile(
                    onTap: () => open(row.id),
                    leading: Icon(
                      Icons.warning_amber_rounded,
                      color: row.status == 'WARN' ? c.tertiary : c.error,
                    ),
                    title: Text(row.name),
                    subtitle: Text(
                      row.message,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                    ),
                    trailing: const Icon(Icons.chevron_right),
                  ),
              ],
            ),
            padding: 5,
          ),
        ],
      ],
    );
  }
}
