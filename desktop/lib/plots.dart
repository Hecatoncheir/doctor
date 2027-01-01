part of 'main.dart';

String decimal(num value, [int digits = 1]) =>
    value.toStringAsFixed(digits).replaceAll('.', ',');

class Trend extends StatefulWidget {
  const Trend(this.data, this.color, this.interval, {this.minutes, super.key});
  final List<Sample> data;
  final Color color;
  final int interval;
  final int? minutes;
  @override
  State<Trend> createState() => _TrendState();
}

class _TrendState extends State<Trend> {
  double? cursor;
  @override
  Widget build(BuildContext context) {
    final c = Theme.of(context).colorScheme;
    final plot = CustomPaint(
      size: Size.infinite,
      painter: TrendPainter(
        widget.data,
        widget.color,
        c,
        widget.interval,
        widget.minutes,
        cursor,
      ),
    );
    if (widget.minutes == null) return plot;
    return MouseRegion(
      onHover: (e) => setState(() => cursor = e.localPosition.dx),
      onExit: (_) => setState(() => cursor = null),
      child: plot,
    );
  }
}

class TrendPainter extends CustomPainter {
  TrendPainter(
    this.data,
    this.color,
    this.scheme,
    this.interval,
    this.minutes,
    this.cursor,
  );
  final List<Sample> data;
  final Color color;
  final ColorScheme scheme;
  final int interval;
  final int? minutes;
  final double? cursor;

  TextPainter label(String text, Color color) {
    return TextPainter(
      text: TextSpan(
        text: text,
        style: mono.copyWith(fontSize: 12, color: color),
      ),
      textDirection: TextDirection.ltr,
    )..layout();
  }

  void grid(Canvas canvas, Rect area, int start, int span) {
    for (var i = 0; i <= 4; i++) {
      final y = area.bottom - area.height * i / 4;
      label(
        '${i * 25} %',
        scheme.onSurfaceVariant,
      ).paint(canvas, Offset(0, y - 8));
      final pen = Paint()
        ..color = scheme.outlineVariant
        ..strokeWidth = 1;
      for (double x = area.left; x < area.right; x += 6) {
        canvas.drawLine(Offset(x, y), Offset(x + 3, y), pen);
      }
    }
    final count = area.width > 550 ? 5 : 3;
    for (var i = 0; i <= count; i++) {
      final t = DateTime.fromMillisecondsSinceEpoch(
        start + (span * i / count).round(),
      );
      final txt = timeOf(t);
      final l = label(
        minutes == 1 ? txt : txt.substring(0, 5),
        scheme.onSurfaceVariant,
      );
      l.paint(
        canvas,
        Offset(
          area.left + area.width * i / count - l.width / 2,
          area.bottom + 12,
        ),
      );
    }
  }

  // Касательные горизонтальны на концах каждого сегмента, экстремумы остаются в пределах замеров.
  void line(Canvas canvas, Rect area, List<Offset> points) {
    if (points.isEmpty) return;
    final path = Path()..moveTo(points.first.dx, points.first.dy);
    for (var i = 1; i < points.length; i++) {
      final a = points[i - 1], b = points[i];
      final dx = (b.dx - a.dx) * .4;
      path.cubicTo(a.dx + dx, a.dy, b.dx - dx, b.dy, b.dx, b.dy);
    }
    final fill = Path.from(path)
      ..lineTo(points.last.dx, area.bottom)
      ..lineTo(points.first.dx, area.bottom)
      ..close();
    canvas.drawPath(
      fill,
      Paint()
        ..shader =
            LinearGradient(
              begin: Alignment.topCenter,
              end: Alignment.bottomCenter,
              colors: [
                color.withValues(alpha: .30),
                color.withValues(alpha: .015),
              ],
            ).createShader(
              Rect.fromLTRB(
                area.left,
                points.map((p) => p.dy).reduce(math.min) - 1,
                area.right,
                area.bottom,
              ),
            ),
    );
    canvas.drawPath(
      path,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = minutes == null ? 1.9 : 2.4
        ..strokeCap = StrokeCap.round
        ..strokeJoin = StrokeJoin.round
        ..color = color,
    );
    canvas.drawCircle(
      points.last,
      minutes == null ? 2.7 : 4,
      Paint()..color = color,
    );
  }

  @override
  void paint(Canvas canvas, Size size) {
    final small = minutes == null;
    final area = small
        ? Rect.fromLTWH(3, 3, size.width - 6, size.height - 6)
        : Rect.fromLTRB(52, 12, size.width - 32, size.height - 33);
    if (area.isEmpty) return;
    final end = data.isEmpty
        ? DateTime.now().millisecondsSinceEpoch
        : data.last.time;
    final span = (minutes ?? 1) * 60000;
    final start = small && data.length > 1
        ? math.max(end - span, data.first.time)
        : end - span;
    if (!small) grid(canvas, area, start, span);
    final entries = data.where((p) => p.time >= start).toList();
    final values = entries.map((p) => p.value).whereType<double>().toList();
    if (values.isEmpty) return;
    final lo = small ? math.max(0.0, values.reduce(math.min) - 2) : 0.0;
    final hi = small ? math.min(100.0, values.reduce(math.max) + 2) : 100.0;
    final points = <Offset>[];
    int? prev;
    Offset? nearest;
    Sample? sample;
    for (final p in entries) {
      if (p.value == null ||
          (prev != null && p.time - prev > interval * 1800)) {
        line(canvas, area, points);
        points.clear();
      }
      prev = p.time;
      if (p.value == null) continue;
      final x = area.left + area.width * (p.time - start) / (end - start);
      final y =
          area.bottom - area.height * ((p.value! - lo) / (hi - lo)).clamp(0, 1);
      points.add(Offset(x, y));
      if (cursor != null &&
          (nearest == null ||
              (cursor! - x).abs() < (cursor! - nearest.dx).abs())) {
        nearest = points.last;
        sample = p;
      }
    }
    line(canvas, area, points);
    if (nearest == null ||
        sample == null ||
        (cursor! - nearest.dx).abs() > 32) {
      return;
    }
    canvas.drawLine(
      Offset(nearest.dx, area.top),
      Offset(nearest.dx, area.bottom),
      Paint()..color = color.withValues(alpha: .6),
    );
    canvas.drawCircle(nearest, 5, Paint()..color = color);
    final time = timeOf(DateTime.fromMillisecondsSinceEpoch(sample.time));
    final caption = label(
      '$time   ${decimal(sample.value!)} %',
      scheme.onSurface,
    );
    final at = Offset(
      (nearest.dx - caption.width / 2).clamp(
        area.left,
        area.right - caption.width,
      ),
      nearest.dy < 50 ? nearest.dy + 20 : nearest.dy - 36,
    );
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        (at & caption.size).inflate(6),
        const Radius.circular(7),
      ),
      Paint()..color = scheme.surface,
    );
    caption.paint(canvas, at);
  }

  @override
  bool shouldRepaint(TrendPainter old) => true;
}

class Meter extends StatelessWidget {
  const Meter(this.value, this.color, {this.limit, super.key});
  final double value;
  final Color color;
  final double? limit;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (_, box) => SizedBox(
      height: 14,
      child: Stack(
        alignment: Alignment.centerLeft,
        children: [
          LinearProgressIndicator(
            value: value.clamp(0, 1),
            backgroundColor: Theme.of(context).colorScheme.outlineVariant
                .withValues(alpha: .6),
            color: color,
            borderRadius: BorderRadius.circular(9),
            minHeight: 7,
          ),
          if (limit != null)
            Positioned(
              left: (box.maxWidth - 2) * limit!.clamp(0, 1),
              child: Container(
                width: 2,
                height: 14,
                color: Theme.of(context).colorScheme.onSurfaceVariant,
              ),
            ),
        ],
      ),
    ),
  );
}

class SensorTable extends StatelessWidget {
  const SensorTable(this.row, {super.key});
  final pb.Reading row;
  @override
  Widget build(BuildContext context) {
    final c = Theme.of(context).colorScheme;
    final channels = row.metrics.where(
      (m) =>
          m.unit == '°C' &&
          !RegExp(r'\.(limit|critical|advisory)$').hasMatch(m.key),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(context.t('sensors'), style: heading.copyWith(fontSize: 19)),
        const SizedBox(height: 16),
        for (final m in channels) sensor(context, c, m),
        const Divider(height: 28),
      ],
    );
  }

  Widget sensor(BuildContext context, ColorScheme c, pb.Metric m) {
    final max = metric(row, '${m.key}.limit');
    final critical = metric(row, '${m.key}.critical');
    final estimate = metric(row, '${m.key}.advisory');
    final threshold = max ?? critical ?? estimate;
    final scale = math.max(100.0, math.max(m.value, threshold ?? 0) * 1.1);
    final hot = threshold != null && m.value >= threshold;
    final color = critical != null && m.value >= critical
        ? c.error
        : hot
        ? c.tertiary
        : c.primary;
    final title = max != null
        ? context.t('limit')
        : estimate != null
        ? context.t('advisory')
        : context.t('critical');
    return Padding(
      padding: const EdgeInsets.only(bottom: 13),
      child: Row(
        children: [
          Expanded(
            flex: 5,
            child: Tooltip(
              message: m.label,
              child: Text(
                m.label,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ),
          const SizedBox(width: 8),
          Text(
            '${decimal(m.value)} °C',
            style: mono.copyWith(color: hot ? color : null),
          ),
          const SizedBox(width: 14),
          Expanded(
            flex: 4,
            child: Meter(
              m.value / scale,
              color,
              limit: threshold == null ? null : threshold / scale,
            ),
          ),
          SizedBox(
            width: 84,
            child: Tooltip(
              message: threshold == null ? context.t('noLimit') : title,
              child: Text(
                threshold == null
                    ? '—'
                    : '${estimate != null ? "≈" : ""}${decimal(threshold, threshold == threshold.round() ? 0 : 1)} °C',
                textAlign: TextAlign.end,
                style: mono.copyWith(color: c.onSurfaceVariant, fontSize: 13),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
