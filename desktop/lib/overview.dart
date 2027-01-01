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
    final n = results.length - pending;
    final title = session.checking
        ? 'Идёт проверка'
        : n == 0
        ? 'Нет результатов'
        : count > 0
        ? 'Требуют внимания · $count'
        : 'Нет предупреждений';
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
                      session.checking
                          ? 'Проверяем систему'
                          : session.last == null
                          ? 'Локальная диагностика'
                          : 'Обновлено в ${timeOf(session.last!)}',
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
                Text('Результатов · $n      По запросу · $pending'),
                const SizedBox(height: 17),
                OutlinedButton.icon(
                  onPressed: () => open(null),
                  icon: const Icon(Icons.arrow_forward, size: 17),
                  label: Text('Все проверки (${results.length})'),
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
              child: Text('Ресурсы', style: heading.copyWith(fontSize: 22)),
            ),
            TextButton(
              onPressed: () => monitor('cpu.usage'),
              child: const Text('Мониторинг  →'),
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
                contentPadding: EdgeInsets.zero,
                onTap: agent,
                leading: Icon(Icons.terminal, color: c.primary),
                title: const Text('Действия MCP'),
                subtitle: Text(
                  session.events.isEmpty
                      ? 'Ожидание вызовов агента'
                      : 'Последние операции',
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
                    eventText(group.first),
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
          Text('Требуют внимания', style: heading.copyWith(fontSize: 22)),
          const SizedBox(height: 12),
          Panel(
            Column(
              children: [
                for (final row in warnings)
                  ListTile(
                    onTap: () => open(row.id),
                    leading: Icon(
                      Icons.warning_amber_rounded,
                      color: row.status == 'WARN' ? amber : c.error,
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
