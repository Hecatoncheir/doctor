part of 'main.dart';

enum Resource {
  cpu('cpu.usage', 'Процессор', 'Загрузка процессора', Icons.memory, mint, 2),
  ram(
    'system.memory',
    'Память',
    'Использование памяти',
    Icons.view_week_outlined,
    Color(0xffb299ff),
    2,
  ),
  gpu(
    'gpu.usage',
    'Видеокарта',
    'Загрузка видеокарты',
    Icons.developer_board,
    blue,
    3,
  ),
  disk(
    'storage.space',
    'Диск',
    'Системный раздел',
    Icons.storage_rounded,
    amber,
    30,
  );

  const Resource(
    this.id,
    this.name,
    this.title,
    this.icon,
    this.tint,
    this.interval,
  );
  final String id, name, title;
  final IconData icon;
  final Color tint;
  final int interval;
  Color color(ColorScheme c) => c.brightness == Brightness.dark
      ? tint
      : Color.lerp(tint, Colors.black, .36)!;
}

class ResourceCards extends StatelessWidget {
  const ResourceCards(this.session, this.choose, {this.selected, super.key});
  final DoctorSession session;
  final ValueChanged<String> choose;
  final String? selected;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (_, box) {
      final n = box.maxWidth < 810 ? 2 : 4;
      return Wrap(
        spacing: 14,
        runSpacing: 14,
        children: [
          for (final r in Resource.values)
            SizedBox(
              width: (box.maxWidth - 14 * (n - 1)) / n,
              child: card(context, r),
            ),
        ],
      );
    },
  );

  Widget card(BuildContext context, Resource r) {
    final c = Theme.of(context).colorScheme;
    final color = r.color(c);
    final row = session.liveRows[r.id] ?? session.rows[r.id];
    final value = percent(row);
    final capacity = metric(row, 'capacity'), free = metric(row, 'available');
    final ram = r == Resource.ram && capacity != null && free != null;
    final data = session.samples[r.id] ?? [];
    return Semantics(
      selected: r.id == selected,
      button: true,
      child: Material(
        type: MaterialType.transparency,
        child: InkWell(
          onTap: () => choose(r.id),
          borderRadius: BorderRadius.circular(16),
          child: Panel(
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Icon(r.icon, color: color, size: 21),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Text(
                        r.name,
                        style: TextStyle(
                          color: c.onSurfaceVariant,
                          fontWeight: FontWeight.w700,
                          fontSize: 15,
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 10),
                SizedBox(
                  height: 39,
                  child: Align(
                    alignment: Alignment.centerLeft,
                    child: FittedBox(
                      fit: BoxFit.scaleDown,
                      child: Text.rich(
                        TextSpan(
                          style: mono.copyWith(
                            fontSize: 29,
                            color: c.onSurface,
                          ),
                          children: [
                            TextSpan(
                              text: ram
                                  ? decimal(capacity - free)
                                  : value == null
                                  ? '—'
                                  : decimal(value, r == Resource.disk ? 1 : 0),
                            ),
                            TextSpan(
                              text: ram
                                  ? ' / ${decimal(capacity)} ГиБ'
                                  : value != null
                                  ? ' %'
                                  : '',
                              style: mono.copyWith(
                                color: c.onSurfaceVariant,
                                fontSize: 16,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
                const SizedBox(height: 9),
                SizedBox(
                  height: 48,
                  child: value == null
                      ? Align(
                          alignment: Alignment.centerLeft,
                          child: Text(
                            row == null
                                ? 'Вне профиля'
                                : row.status == 'MANUAL'
                                ? 'По запросу'
                                : 'Нет данных',
                            style: TextStyle(color: c.onSurfaceVariant),
                          ),
                        )
                      : r == Resource.disk
                      ? Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Meter(value / 100, color),
                            if (free != null)
                              FittedBox(
                                fit: BoxFit.scaleDown,
                                child: Text(
                                  '${decimal(free)} ГиБ свободно',
                                  style: TextStyle(
                                    color: c.onSurfaceVariant,
                                    fontSize: 13,
                                  ),
                                ),
                              ),
                          ],
                        )
                      : Trend(data, color, row?.intervalSeconds ?? r.interval),
                ),
              ],
            ),
            border: r.id == selected ? color : null,
          ),
        ),
      ),
    );
  }
}

class Monitor extends StatefulWidget {
  const Monitor(this.session, this.id, this.choose, this.open, {super.key});
  final DoctorSession session;
  final String id;
  final ValueChanged<String> choose, open;
  @override
  State<Monitor> createState() => _MonitorState();
}

class _MonitorState extends State<Monitor> {
  int minutes = 5;
  @override
  Widget build(BuildContext context) {
    final session = widget.session;
    final r = Resource.values.firstWhere((r) => r.id == widget.id);
    final row = session.liveRows[r.id] ?? session.rows[r.id];
    final c = Theme.of(context).colorScheme;
    final color = r.color(c);
    final data = session.samples[r.id] ?? [];
    final interval = row?.intervalSeconds ?? r.interval;
    final value = percent(row);
    final others =
        session.liveRows.values
            .where(
              (row) =>
                  row.metrics.isNotEmpty &&
                  !Resource.values.any((r) => r.id == row.id),
            )
            .toList()
          ..sort((a, b) => a.id.compareTo(b.id));
    return ListView(
      children: [
        ResourceCards(session, widget.choose, selected: widget.id),
        const SizedBox(height: 22),
        Panel(
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(
                width: double.infinity,
                child: Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  spacing: 22,
                  runSpacing: 10,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(r.title, style: heading.copyWith(fontSize: 23)),
                    SegmentedButton<int>(
                      showSelectedIcon: false,
                      segments: [
                        for (final n in [1, 5, 15])
                          ButtonSegment(value: n, label: Text('$n мин')),
                      ],
                      selected: {minutes},
                      onSelectionChanged: (v) =>
                          setState(() => minutes = v.first),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 12),
              Wrap(
                spacing: 20,
                children: [
                  Text(
                    '●   ${r.name} · ${value == null ? "—" : "${decimal(value)} %"}',
                    style: TextStyle(color: color, fontWeight: FontWeight.w700),
                  ),
                  Text(
                    session.liveError ??
                        (session.paused
                            ? 'На паузе'
                            : interval > 0
                            ? 'Интервал замеров · $interval с'
                            : 'Нет активных замеров'),
                    style: TextStyle(color: c.onSurfaceVariant),
                  ),
                ],
              ),
              const SizedBox(height: 16),
              SizedBox(
                height: 210,
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    Trend(data, color, interval, minutes: minutes),
                    if (data.isEmpty || value == null)
                      Center(
                        child: Text(
                          row == null
                              ? 'Проверка вне профиля. Выберите её в настройках Doctor.'
                              : row.status == 'MANUAL'
                              ? 'Отключён автоматический запуск'
                              : value == null
                              ? 'Нет доступных показаний'
                              : 'Ожидаем замеры…',
                          textAlign: TextAlign.center,
                        ),
                      ),
                  ],
                ),
              ),
            ],
          ),
          padding: 24,
        ),
        const SizedBox(height: 18),
        Row(
          children: [
            Expanded(
              child: Text(
                'Другие показатели',
                style: heading.copyWith(fontSize: 21),
              ),
            ),
            if (session.rows.containsKey(r.id))
              TextButton(
                onPressed: () => widget.open(r.id),
                child: const Text('К проверке  →'),
              ),
          ],
        ),
        const SizedBox(height: 10),
        if (others.isEmpty)
          const Text(
            'Здесь появятся дополнительные метрики выбранного профиля.',
          ),
        LayoutBuilder(
          builder: (_, box) => Wrap(
            spacing: 14,
            runSpacing: 12,
            children: [
              for (final item in others)
                SizedBox(
                  width: box.maxWidth < 730
                      ? box.maxWidth
                      : (box.maxWidth - 14) / 2,
                  child: extra(item, c),
                ),
            ],
          ),
        ),
      ],
    );
  }

  Widget extra(pb.Reading item, ColorScheme c) {
    final temp = item.metrics.first.unit == '°C';
    final m = temp
        ? item.metrics
                  .where(
                    (m) =>
                        !RegExp(r'\.(limit|critical|advisory)$')
                            .hasMatch(m.key),
                  )
                  .fold<pb.Metric?>(
                    null,
                    (best, m) =>
                        best == null || m.value > best.value ? m : best,
                  ) ??
              item.metrics.first
        : item.metrics.first;
    return Panel(
      ListTile(
        onTap: () => widget.open(item.id),
        leading: Icon(
          temp ? Icons.thermostat : Icons.speed,
          color: warning(item) ? amber : c.primary,
        ),
        title: Text(item.name, maxLines: 2, overflow: TextOverflow.ellipsis),
        trailing: Text('${decimal(m.value)} ${m.unit}', style: mono),
      ),
      padding: 5,
    );
  }
}
