part of 'main.dart';

String statusLabel(BuildContext context, String status) => switch (status) {
  'WAIT' => context.t('queued'),
  'RUN' => context.t('progress'),
  'MANUAL' => context.t('manual'),
  _ => status,
};

class CheckStatus extends StatelessWidget {
  const CheckStatus(this.status, {super.key});
  final String status;

  @override
  Widget build(BuildContext context) {
    final c = Theme.of(context).colorScheme;
    final (icon, color) = switch (status) {
      'PASS' => (Icons.check_circle_outline_rounded, c.primary),
      'INFO' => (Icons.info_outline_rounded, c.secondary),
      'WARN' => (Icons.warning_amber_rounded, c.tertiary),
      'FAIL' || 'ERROR' || 'CRITICAL' => (Icons.cancel_outlined, c.error),
      'SKIP' => (Icons.block_rounded, c.onSurfaceVariant),
      'MANUAL' => (Icons.play_circle_outline_rounded, c.onSurfaceVariant),
      'WAIT' => (Icons.circle_outlined, c.onSurfaceVariant),
      _ => (Icons.help_outline_rounded, c.tertiary),
    };
    return Semantics(
      label: statusLabel(context, status),
      child: SizedBox.square(
        dimension: 20,
        child: status == 'RUN'
            ? const CircularProgressIndicator(strokeWidth: 2.2)
            : Icon(icon, size: 20, color: color),
      ),
    );
  }
}

class CheckProgress extends StatelessWidget {
  const CheckProgress({super.key});

  @override
  Widget build(BuildContext context) => const Positioned(
    bottom: 0,
    left: 10,
    right: 10,
    child: RepaintBoundary(child: LinearProgressIndicator(minHeight: 2)),
  );
}

class CheckGroup extends StatelessWidget {
  const CheckGroup(
    this.rows, {
    required this.closed,
    required this.run,
    required this.toggle,
    super.key,
  });
  final List<pb.Reading> rows;
  final bool closed;
  final VoidCallback? run;
  final VoidCallback? toggle;

  String get status {
    final states = rows.map((r) => r.status).toSet();
    for (final s in const [
      'RUN',
      'ERROR',
      'CRITICAL',
      'FAIL',
      'WARN',
      'UNKNOWN',
      'WAIT',
      'PASS',
      'INFO',
      'SKIP',
    ]) {
      if (states.contains(s)) return s;
    }
    return 'MANUAL';
  }

  @override
  Widget build(BuildContext context) {
    final total = rows.where((r) => r.status != 'MANUAL').length;
    final done = total - rows.where(isPending).length;
    final c = Theme.of(context).colorScheme;
    return Material(
      color: c.onSurface.withValues(alpha: .045),
      shape: rowShape,
      clipBehavior: Clip.antiAlias,
      child: Stack(
        fit: StackFit.expand,
        children: [
          InkWell(
            onTap: toggle,
            child: Padding(
              padding: const EdgeInsets.only(left: 10),
              child: Row(
                children: [
                  Icon(
                    closed ? Icons.chevron_right : Icons.expand_more,
                    size: 19,
                  ),
                  const SizedBox(width: 6),
                  CheckStatus(status),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Text(
                      rows.first.groupName,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(fontWeight: FontWeight.w800),
                    ),
                  ),
                  Text(
                    total == 0 ? '${rows.length}' : '$done/$total',
                    style: mono.copyWith(color: c.onSurfaceVariant),
                  ),
                  IconButton(
                    tooltip: context.t('runGroup'),
                    onPressed: run,
                    icon: const Icon(Icons.play_arrow_rounded, size: 20),
                  ),
                ],
              ),
            ),
          ),
          if (status == 'RUN') const CheckProgress(),
        ],
      ),
    );
  }
}
