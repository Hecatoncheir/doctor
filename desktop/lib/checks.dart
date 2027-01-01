part of 'main.dart';

class Checks extends StatefulWidget {
  const Checks(this.session, {super.key, this.initial, this.operation});
  final pb.Event? operation;
  final DoctorSession session;
  final String? initial;
  @override
  State<Checks> createState() => _ChecksState();
}

class _ChecksState extends State<Checks> {
  late String? selected = widget.initial;
  String query = '';
  bool onlyWarnings = false;
  final scroll = ScrollController();
  final search = TextEditingController();
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !scroll.hasClients || selected == null) return;
      final index = filtered().indexWhere((r) => r.id == selected);
      if (index < 0) return;
      final offset = index * 68.0 - scroll.position.viewportDimension / 2 + 34;
      scroll.jumpTo(offset.clamp(0, scroll.position.maxScrollExtent));
    });
  }

  @override
  void dispose() {
    search.dispose();
    scroll.dispose();
    super.dispose();
  }

  Widget detail(pb.Reading row, bool narrow) {
    return Panel(
      ListView(
        key: ValueKey(row.id),
        children: [
          if (narrow)
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: () => setState(() => selected = null),
                icon: const Icon(Icons.arrow_back),
                label: Text(context.t('list')),
              ),
            ),
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                row.status,
                style: mono.copyWith(
                  color: warning(row)
                      ? Theme.of(context).colorScheme.tertiary
                      : Theme.of(context).colorScheme.primary,
                ),
              ),
              OutlinedButton.icon(
                onPressed: widget.session.checking || !widget.session.online
                    ? null
                    : () => widget.session.run(row.id),
                icon: const Icon(Icons.refresh),
                label: Text(context.t('retry')),
              ),
            ],
          ),
          const SizedBox(height: 16),
          Text(row.name, style: heading.copyWith(fontSize: 24)),
          const SizedBox(height: 6),
          SelectableText(row.id, style: mono),
          const SizedBox(height: 18),
          SelectableText(row.message, style: const TextStyle(fontSize: 17)),
          const Divider(height: 32),
          if (row.id == 'hardware.sensors' && row.metrics.isNotEmpty ||
              row.id == 'gpu.temperature' && row.metrics.isNotEmpty)
            SensorTable(row)
          else
            for (final m in row.metrics)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: Row(
                  children: [
                    Expanded(child: Text(m.label)),
                    Text(
                      '${m.value.toStringAsFixed(2)} ${m.unit}',
                      style: mono,
                    ),
                  ],
                ),
              ),
          for (final text in row.details)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 6),
              child: SelectableText(text),
            ),
          const SizedBox(height: 20),
          SelectableText('doctor check ${row.id}', style: mono),
        ],
      ),
    );
  }

  List<pb.Reading> filtered() {
    final all = {
      for (final row in widget.operation?.catalog ?? <pb.Reading>[])
        row.id: row,
      ...widget.session.rows,
    };
    final op = widget.operation;
    if (op != null &&
        (op.tool == 'doctor_diagnose' || op.tool == 'doctor_check')) {
      final readings = widget.session.events
          .where((e) => e.hasReading() && operationId(e) == operationId(op))
          .map((e) => e.reading);
      if (op.tool == 'doctor_diagnose' || readings.length > 1) all.clear();
      for (final row in readings) {
        final latest = widget.session.rows[row.id];
        all[row.id] =
            latest != null &&
                latest.unixMs > row.unixMs &&
                widget.session.last != null &&
                widget.session.last!.millisecondsSinceEpoch > op.unixMs.toInt()
            ? latest
            : row;
      }
    }
    return all.values
        .where(
          (r) =>
              (!onlyWarnings || warning(r)) &&
              '${r.name} ${r.id} ${r.status}'.toLowerCase().contains(query),
        )
        .toList()
      ..sort((a, b) => a.id.compareTo(b.id));
  }

  @override
  Widget build(BuildContext context) {
    final rows = filtered();
    final op = widget.operation;
    final content =
        op?.phase == pb.Event_Phase.STARTED &&
            (rows.isEmpty ||
                selected != null && !rows.any((r) => r.id == selected))
        ? Center(child: Text(context.t('waitingMcp')))
        : body(rows);
    if (op == null) return content;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Material(
          color: Theme.of(context).colorScheme.primary.withValues(alpha: .09),
          shape: rowShape,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  [
                    'MCP',
                    context.t(op.tool),
                    op.target,
                    phase(context, op),
                  ].where((s) => s.isNotEmpty).join('  ·  '),
                  style: const TextStyle(fontWeight: FontWeight.w700),
                ),
                if (op.summary.isNotEmpty)
                  ConstrainedBox(
                    constraints: const BoxConstraints(maxHeight: 82),
                    child: SingleChildScrollView(
                      child: Text(op.summary.join('  ·  ')),
                    ),
                  ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 12),
        Expanded(child: content),
      ],
    );
  }

  Widget body(List<pb.Reading> rows) {
    final row =
        rows.where((r) => r.id == selected).firstOrNull ?? rows.firstOrNull;
    return LayoutBuilder(
      builder: (context, box) {
        final narrow = box.maxWidth < 820;
        final list = Panel(
          ListView.builder(
            controller: scroll,
            itemExtent: 68,
            itemCount: rows.length,
            itemBuilder: (_, i) {
              final item = rows[i];
              return ListTile(
                selected: item == row,
                selectedTileColor: Theme.of(context).colorScheme.primary
                    .withValues(alpha: .1),
                title: Text(
                  item.name,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
                subtitle: Text(item.status, style: mono),
                leading: Icon(
                  warning(item)
                      ? Icons.warning_amber_rounded
                      : Icons.circle_outlined,
                  color: warning(item)
                      ? Theme.of(context).colorScheme.tertiary
                      : null,
                  size: 20,
                ),
                onTap: () => setState(() => selected = item.id),
              );
            },
          ),
          padding: 5,
        );
        if (narrow && row != null && selected == row.id) {
          return detail(row, true);
        }
        return Column(
          children: [
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: search,
                    decoration: InputDecoration(
                      prefixIcon: Icon(Icons.search),
                      hintText: context.t('search'),
                      border: OutlineInputBorder(),
                    ),
                    onChanged: (v) => setState(() {
                      query = v.toLowerCase();
                      selected = null;
                    }),
                  ),
                ),
                const SizedBox(width: 14),
                FilterChip(
                  label: Text(context.t('issues')),
                  selected: onlyWarnings,
                  onSelected: (v) => setState(() {
                    onlyWarnings = v;
                    selected = null;
                  }),
                ),
              ],
            ),
            const SizedBox(height: 16),
            Expanded(
              child: row == null
                  ? Center(child: Text(context.t('empty')))
                  : narrow
                  ? list
                  : Row(
                      children: [
                        SizedBox(width: box.maxWidth * .38, child: list),
                        const SizedBox(width: 16),
                        Expanded(child: detail(row, false)),
                      ],
                    ),
            ),
          ],
        );
      },
    );
  }
}
