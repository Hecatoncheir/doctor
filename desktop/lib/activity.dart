part of 'main.dart';

String phase(BuildContext context, pb.Event e) => switch (e.phase) {
  pb.Event_Phase.STARTED => context.t('started'),
  pb.Event_Phase.PROGRESS =>
    e.status.isEmpty ? context.t('progress') : statusLabel(context, e.status),
  pb.Event_Phase.AWAITING => context.t('awaiting'),
  pb.Event_Phase.COMPLETED => context.t('completed'),
  pb.Event_Phase.FAILED => context.t('failed'),
  pb.Event_Phase.CANCELLED => context.t('cancelled'),
  pb.Event_Phase.REPLACED => context.t('replaced'),
  pb.Event_Phase.EXPIRED => context.t('expired'),
  pb.Event_Phase.GAP => context.t('gap'),
  _ => context.t('connecting'),
};
String operationId(pb.Event e) => '${e.instance}/${e.session}/${e.operation}';
const checkTools = {
  'doctor_check',
  'doctor_diagnose',
  'doctor_explain',
  'doctor_list',
};
const tools = {
  ...checkTools,
  'doctor_plan',
  'doctor_apply',
  'doctor_journal',
  'doctor_history',
  'doctor_background',
};
String eventText(BuildContext context, pb.Event e) => [
  e.tool,
  e.target,
  phase(context, e),
].where((s) => s.isNotEmpty).join(' · ');
String eventTime(pb.Event e) => e.unixMs.toInt() == 0
    ? ''
    : timeOf(DateTime.fromMillisecondsSinceEpoch(e.unixMs.toInt()));

// Находим связанный план и для ранних этапов вызова, когда токен ещё не был проверен.
List<List<pb.Event>> groupEvents(List<pb.Event> events) {
  final links = {
    for (final e in events)
      if (e.planId.isNotEmpty) e.operation: e.planId,
  };
  final groups = <String, List<pb.Event>>{};
  for (final e in events) {
    final id = e.phase == pb.Event_Phase.GAP
        ? 'gap/${e.sequence}'
        : links[e.operation] ?? e.operation;
    groups.putIfAbsent('${e.instance}/${e.session}/$id', () => []).add(e);
  }
  return groups.values.toList();
}

class CopyInstructions extends StatelessWidget {
  const CopyInstructions(this.session, {super.key});
  final DoctorSession session;

  Future<void> copy(BuildContext context) async {
    final text = session.mcpInstructions;
    try {
      await Clipboard.setData(ClipboardData(text: text));
    } on PlatformException {
      if (!context.mounted) return;
      await showDialog<void>(
        context: context,
        builder: (context) => AlertDialog(
          title: Text(context.t('manualCopy')),
          content: SingleChildScrollView(child: SelectableText(text)),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context),
              child: Text(context.t('close')),
            ),
          ],
        ),
      );
      return;
    }
    if (!context.mounted) return;
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(SnackBar(content: Text(context.t('copied'))));
  }

  @override
  Widget build(BuildContext context) => IconButton(
    tooltip: context.t('copy'),
    onPressed: () => copy(context),
    icon: const Icon(Icons.copy_rounded, size: 20),
  );
}

class Activity extends StatelessWidget {
  const Activity(this.events, {super.key, this.focused, required this.open});
  final ValueChanged<pb.Event> open;
  final String? focused;
  final List<pb.Event> events;
  @override
  Widget build(BuildContext context) {
    if (events.isEmpty) {
      return Center(
        child: Text(
          '${context.t('noAgent')}\n${context.t('setupAgent')}',
          textAlign: TextAlign.center,
        ),
      );
    }
    final groups = groupEvents(events);
    final index = groups.indexWhere(
      (group) => group.any((e) => operationId(e) == focused),
    );
    if (index > 0) groups.insert(0, groups.removeAt(index));
    return ListView.separated(
      itemCount: groups.length,
      separatorBuilder: (_, _) => const SizedBox(height: 10),
      itemBuilder: (_, index) => OperationTile(
        groups[index],
        open: open,
        focused: groups[index].any((e) => operationId(e) == focused)
            ? focused
            : null,
      ),
    );
  }
}

class OperationTile extends StatelessWidget {
  const OperationTile(
    this.events, {
    super.key,
    this.focused,
    required this.open,
  });
  final ValueChanged<pb.Event> open;
  final String? focused;
  final List<pb.Event> events;
  @override
  Widget build(BuildContext context) {
    final e = events.first;
    final c = Theme.of(context).colorScheme;
    final color = switch (e.phase) {
      pb.Event_Phase.FAILED => c.error,
      pb.Event_Phase.AWAITING || pb.Event_Phase.GAP => c.tertiary,
      pb.Event_Phase.COMPLETED => c.primary,
      _ => c.onSurfaceVariant,
    };
    final summary = [
      eventTime(e),
      e.tool,
      if (e.count > 0) '${context.t("results")} · ${e.count}',
      if (e.risk.isNotEmpty) '${context.t("risk")} · ${e.risk}',
      if (e.rights.isNotEmpty) '${context.t("rights")} · ${e.rights}',
    ].where((v) => v.isNotEmpty).join('    ');
    final title = [
      context.t(e.tool),
      e.target,
      phase(context, e),
    ].where((v) => v.isNotEmpty).join(' · ');
    return Panel(
      ExpansionTile(
        initiallyExpanded: focused != null,
        key: PageStorageKey(
          '$focused/${e.instance}/${e.session}/${e.planId.isEmpty ? e.operation : e.planId}/${e.phase == pb.Event_Phase.GAP ? e.sequence : 0}',
        ),
        shape: rowShape,
        collapsedShape: rowShape,
        clipBehavior: Clip.antiAlias,
        leading: Icon(Icons.terminal, color: color),
        title: Text(title, style: const TextStyle(fontWeight: FontWeight.w700)),
        subtitle: Text(summary),
        childrenPadding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
        expandedCrossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const Divider(),
          for (final line in e.summary)
            Padding(
              padding: const EdgeInsets.only(bottom: 6),
              child: Text(line),
            ),
          if (e.summary.isEmpty &&
              e.count == 0 &&
              e.phase == pb.Event_Phase.COMPLETED &&
              e.tool == 'doctor_journal')
            Text(context.t('noJournal')),
          for (final step in events.reversed)
            if (step.hasReading())
              ListTile(
                leading: CheckStatus(step.reading.status),
                title: Text(step.reading.name),
                subtitle: Text(eventText(context, step), style: mono),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => open(step),
              )
            else
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 6),
                child: SelectableText(
                  key: PageStorageKey("step/${step.sequence}"),
                  '${eventTime(step)}   ${eventText(context, step)}',
                  style: mono,
                ),
              ),
          const SizedBox(height: 14),
          SelectableText(
            key: const PageStorageKey("operation-info"),
            [
              '${context.t("event")}${e.sequence}',
              if (e.session.isNotEmpty)
                '${context.t("session")}    ${e.session}',
              if (e.operation.isNotEmpty)
                '${context.t("operation")} ${e.operation}',
              if (e.planId.isNotEmpty) '${context.t("plan")}     ${e.planId}',
            ].join('\n'),
            style: mono.copyWith(color: c.onSurfaceVariant),
          ),
        ],
      ),
      padding: 6,
    );
  }
}
