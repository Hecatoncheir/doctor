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
  final opened = <String>{};
  final foldedSearch = <String>{};
  bool tracking = false;
  CheckSelection? get selection => widget.session.selection;
  bool get busy => tracking || widget.session.checking;
  bool revealInitial = true;

  bool get canRun => widget.session.online && !busy;

  void start(pb.Reading row, {bool group = false}) {
    // Только запущенная категория свернётся по завершении.
    opened.remove(row.groupName);
    foldedSearch.add(row.groupName);
    if (group) {
      widget.session.runGroup(row.id);
    } else {
      widget.session.run(row.id);
    }
  }

  void syncGroups(Iterable<pb.Reading> rows, bool active) {
    if (tracking && !active) {
      opened.clear();
      foldedSearch.addAll(rows.map((r) => r.groupName));
    }
    if (active != tracking) positioned = false;
    tracking = active;
    if (active) {
      revealInitial = false;
      return;
    }
    if (revealInitial && widget.initial != null) {
      final match = rows.where((r) => r.id == widget.initial).firstOrNull;
      if (match != null) {
        opened.add(match.groupName);
        revealInitial = false;
      }
    }
  }

  bool positioned = false;

  void position(double offset) {
    if (positioned) return;
    positioned = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !scroll.hasClients) return;
      final center = offset - scroll.position.viewportDimension / 2 + 34;
      scroll.jumpTo(center.clamp(0, scroll.position.maxScrollExtent));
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
                statusLabel(context, row.status),
                style: mono.copyWith(
                  color: warning(row)
                      ? Theme.of(context).colorScheme.tertiary
                      : Theme.of(context).colorScheme.primary,
                ),
              ),
              OutlinedButton.icon(
                onPressed: !canRun ? null : () => start(row),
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
    if (!widget.session.checkingAll &&
        op != null &&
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
    final active = {
      for (final row in all.values)
        if (row.status == 'RUN') row.groupName,
    };
    syncGroups(all.values, active.isNotEmpty || widget.session.checkingAll);
    if (tracking) {
      return all.values
          .where(
            (r) =>
                active.contains(r.groupName) &&
                r.status != 'SKIP' &&
                r.status != 'MANUAL',
          )
          .toList()
        ..sort((a, b) {
          final group = a.groupName.compareTo(b.groupName);
          if (group != 0) return group;
          if ((a.status == 'RUN') != (b.status == 'RUN')) {
            return a.status == 'RUN' ? -1 : 1;
          }
          return a.id.compareTo(b.id);
        });
    }
    return all.values
        .where(
          (r) =>
              (!onlyWarnings || warning(r)) &&
              '${r.name} ${r.id} ${r.status} ${r.groupName} ${statusLabel(context, r.status)}'
                  .toLowerCase()
                  .contains(query),
        )
        .toList()
      ..sort((a, b) {
        final group = a.groupName.compareTo(b.groupName);
        return group == 0 ? a.id.compareTo(b.id) : group;
      });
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

  Widget checkList(List<pb.Reading> rows, pb.Reading? current) {
    final groups = <String, List<pb.Reading>>{};
    for (final item in rows) {
      groups.putIfAbsent(item.groupName, () => []).add(item);
    }
    final tiles = <Widget>[];
    const gap = 8.0;
    final searching = query.isNotEmpty || onlyWarnings;
    double offset = 0;
    void separate() {
      if (tiles.isEmpty) return;
      tiles.add(const SizedBox(height: gap));
      offset += gap;
    }

    for (final entry in groups.entries) {
      final name = entry.key;
      if (name.isNotEmpty) {
        separate();
        final batch = selection;
        final running = tracking || batch?.group == name;
        final folded =
            !running &&
            (searching ? foldedSearch.contains(name) : !opened.contains(name));
        Widget header(List<pb.Reading> items) => CheckGroup(
          items,
          closed: folded,
          run: canRun && !items.any(isPending)
              ? () => start(items.first, group: true)
              : null,
          toggle: running
              ? null
              : () => setState(() {
                  final states = searching ? foldedSearch : opened;
                  if (!states.remove(name)) states.add(name);
                }),
        );
        tiles.add(
          SizedBox(
            key: ValueKey('group/$name'),
            height: 44,
            child: batch != null && running
                ? ListenableBuilder(
                    listenable: batch,
                    builder: (_, _) =>
                        header(entry.value.map(batch.current).toList()),
                  )
                : header(entry.value),
          ),
        );
        offset += 44;
        if (folded) continue;
      }
      for (final item in entry.value) {
        separate();
        if (tracking ? item.status == 'RUN' : item.id == selected) {
          position(offset);
        }
        final batch = selection;
        Widget tile(pb.Reading row) => checkTile(row, item.id == current?.id);
        tiles.add(
          SizedBox(
            height: 68,
            key: ValueKey('check/${item.id}'),
            child: batch != null && batch.includes(item)
                ? ListenableBuilder(
                    listenable: batch,
                    builder: (_, _) => tile(batch.current(item)),
                  )
                : tile(item),
          ),
        );
        offset += 68;
      }
    }
    return Panel(ListView(controller: scroll, children: tiles), padding: 5);
  }

  Widget checkTile(pb.Reading item, bool selectedRow) {
    final running = item.status == 'RUN';
    return Stack(
      fit: StackFit.expand,
      children: [
        ListTile(
          selected: selectedRow,
          selectedTileColor: Theme.of(context).colorScheme.primary
              .withValues(alpha: .1),
          contentPadding: EdgeInsets.only(
            left: item.groupName.isEmpty ? 14 : 35,
            right: 10,
          ),
          title: Text(item.name, maxLines: 1, overflow: TextOverflow.ellipsis),
          subtitle: Text(
            statusLabel(context, item.status),
            style: mono,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
          ),
          leading: CheckStatus(item.status),
          trailing: IconButton(
            tooltip: context.t('runOne'),
            onPressed: canRun && !isPending(item) ? () => start(item) : null,
            icon: const Icon(Icons.play_arrow_rounded, size: 20),
          ),
          onTap: busy
              ? null
              : () => setState(() {
                  selected = selectedRow ? null : item.id;
                }),
        ),
        if (running) const CheckProgress(),
      ],
    );
  }

  Widget body(List<pb.Reading> rows) {
    final row = rows.where((r) => r.id == selected).firstOrNull;
    final showDetails = row != null && !tracking;
    return LayoutBuilder(
      builder: (context, box) {
        final narrow = box.maxWidth < 820;
        Widget list() => checkList(rows, row);
        if (narrow && !busy && row != null) {
          return detail(row, true);
        }
        return Column(
          children: [
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: search,
                    enabled: !tracking,
                    decoration: InputDecoration(
                      prefixIcon: Icon(Icons.search),
                      hintText: context.t('search'),
                      border: OutlineInputBorder(
                        borderRadius: BorderRadius.circular(12),
                      ),
                    ),
                    onChanged: (v) => setState(() {
                      foldedSearch.clear();
                      query = v.toLowerCase();
                      selected = null;
                    }),
                  ),
                ),
                const SizedBox(width: 14),
                FilterChip(
                  label: Text(context.t('issues')),
                  selected: onlyWarnings,
                  onSelected: tracking
                      ? null
                      : (v) => setState(() {
                          foldedSearch.clear();
                          onlyWarnings = v;
                          selected = null;
                        }),
                ),
              ],
            ),
            const SizedBox(height: 16),
            Expanded(
              child: rows.isEmpty
                  ? Center(
                      child: Text(context.t(tracking ? 'checking' : 'empty')),
                    )
                  : Row(
                      children: [
                        SizedBox(
                          width: narrow || !showDetails
                              ? box.maxWidth
                              : box.maxWidth * .38,
                          child: list(),
                        ),
                        if (!narrow && showDetails) ...[
                          const SizedBox(width: 16),
                          Expanded(
                            child: IgnorePointer(
                              ignoring: busy,
                              child: ExcludeFocus(
                                excluding: busy,
                                child: Opacity(
                                  opacity: busy ? .45 : 1,
                                  child: detail(row, false),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ],
                    ),
            ),
          ],
        );
      },
    );
  }
}
