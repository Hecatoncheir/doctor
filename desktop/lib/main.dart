import 'dart:math' as math;

import 'package:flutter/services.dart'
    show Clipboard, ClipboardData, PlatformException;
import 'package:material_ui/material_ui.dart';
import 'package:flutter_svg/flutter_svg.dart';

import 'generated/desktop.pb.dart' as pb;
import 'session.dart';
import 'generated/fallback.dart';
part 'settings.dart';
part 'overview.dart';
part 'activity.dart';
part 'checks.dart';
part 'check_status.dart';
part 'monitor.dart';
part 'plots.dart';

void main() => runApp(const DoctorApp());

const rowShape = RoundedRectangleBorder(
  borderRadius: BorderRadius.all(Radius.circular(11)),
);
const mint = Color(0xff61efbf);
const amber = Color(0xffffbd68);
const blue = Color(0xff77b7ff);
const mono = TextStyle(
  fontFamily: 'Plex',
  fontFamilyFallback: ['PlexRu'],
  fontSize: 14,
);
const heading = TextStyle(
  fontFamily: 'Nunito',
  fontFamilyFallback: ['NunitoRu'],
  fontWeight: FontWeight.w800,
);
String timeOf(DateTime date) => [
  date.hour,
  date.minute,
  date.second,
].map((e) => e.toString().padLeft(2, '0')).join(':');
bool warning(pb.Reading r) =>
    const {'WARN', 'CRITICAL', 'FAIL', 'ERROR'}.contains(r.status);

enum Page {
  overview('overview', Icons.grid_view_rounded),
  checks('checks', Icons.fact_check_outlined),
  monitor('monitor', Icons.monitor_heart_outlined),
  agent('agent', Icons.terminal_rounded),
  settings('settings', Icons.settings_outlined);

  const Page(this.label, this.icon);
  final String label;
  final IconData icon;
}

class DoctorApp extends StatefulWidget {
  const DoctorApp({super.key, this.session});
  final DoctorSession? session;
  @override
  State<DoctorApp> createState() => _DoctorAppState();
}

class _DoctorAppState extends State<DoctorApp> {
  late final session = widget.session ?? (DoctorSession()..connect());

  @override
  void dispose() {
    if (widget.session == null) session.dispose();
    super.dispose();
  }

  ThemeData theme(bool dark, pb.AppearanceSettings settings) {
    final accent = dark ? mint : const Color(0xff007558);
    var scheme =
        ColorScheme.fromSeed(
          seedColor: accent,
          brightness: dark ? Brightness.dark : Brightness.light,
        ).copyWith(
          primary: accent,
          onPrimary: dark ? const Color(0xff092820) : Colors.white,
          surface: dark ? const Color(0xff111c2c) : Colors.white,
          onSurface: dark ? const Color(0xfff2f6ff) : const Color(0xff132640),
          onSurfaceVariant: dark
              ? const Color(0xffa1b0c6)
              : const Color(0xff596c84),
          outlineVariant: dark
              ? const Color(0xff243248)
              : const Color(0xffdce4ef),
        );
    var background = dark ? const Color(0xff0a101c) : const Color(0xfff4f7fb);
    final palette = settings.colors;
    if (settings.theme != 'doctor' && palette.isNotEmpty) {
      Color color(String key) =>
          Color(int.parse(palette[key]!.substring(1), radix: 16) | 0xff000000);
      final bg = color('background');
      final light = Color.lerp(Colors.white, color('text'), .32)!;
      background = dark ? bg : light;
      Color ink(String key) =>
          dark ? color(key) : Color.lerp(color(key), bg, .54)!;
      final primary = ink('accent');
      scheme = scheme.copyWith(
        primary: primary,
        onPrimary: primary.computeLuminance() > .4
            ? Colors.black
            : Colors.white,
        surface: dark
            ? Color.lerp(bg, color('text'), .065)
            : Color.lerp(light, Colors.white, .6),
        onSurface: dark ? color('text') : bg,
        onSurfaceVariant: ink('muted'),
        outlineVariant: Color.lerp(
          background,
          color('border'),
          dark ? .84 : .35,
        ),
        error: ink('error'),
        tertiary: ink('warning'),
        secondary: ink('meter'),
      );
    } else {
      scheme = scheme.copyWith(
        tertiary: dark ? amber : Colors.orange.shade900,
        secondary: dark ? const Color(0xffb299ff) : const Color(0xff7357ad),
      );
    }
    return ThemeData(
      colorScheme: scheme,
      fontFamily: 'NunitoSans',
      fontFamilyFallback: const ['NunitoSansRu'],
      scaffoldBackgroundColor: background,
      dividerColor: scheme.outlineVariant,
      listTileTheme: const ListTileThemeData(shape: rowShape),
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          minimumSize: const Size(0, 44),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(11),
          ),
          textStyle: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) => ValueListenableBuilder(
    valueListenable: session.appearance,
    builder: (_, a, _) => _Words(
      a,
      child: MaterialApp(
        title: 'Doctor',
        debugShowCheckedModeBanner: false,
        themeMode: ThemeMode.values.firstWhere(
          (mode) => mode.name == a.mode,
          orElse: () => ThemeMode.system,
        ),
        theme: theme(false, a),
        darkTheme: theme(true, a),
        home: Workspace(
          session: session,
          toggle: (dark) => session.configure(mode: dark ? 'light' : 'dark'),
        ),
      ),
    ),
  );
}

class Workspace extends StatefulWidget {
  const Workspace({required this.session, required this.toggle, super.key});
  final DoctorSession session;
  final ValueChanged<bool> toggle;
  @override
  State<Workspace> createState() => _WorkspaceState();
}

class _WorkspaceState extends State<Workspace> {
  Page page = Page.overview;
  String? selected;
  String resource = 'cpu.usage';
  int seen = 0;
  DoctorSession get session => widget.session;
  String? following;
  int observed = 0;
  bool followEnabled = true;

  @override
  void initState() {
    super.initState();
    observed = session.revision;
    session.addListener(follow);
  }

  @override
  void dispose() {
    session.removeListener(follow);
    super.dispose();
  }

  // Самый новый вызов управляет переходом. Ручная навигация возвращает управление пользователю.
  void follow() {
    if (observed == session.revision) return;
    observed = session.revision;
    final e = session.events.first;
    if (!followEnabled || e.replayed || !tools.contains(e.tool)) return;
    final id = operationId(e);
    if (e.phase == pb.Event_Phase.STARTED) {
      setState(() {
        following = id;
        selected = null;
        if (e.tool == 'doctor_check' || e.tool == 'doctor_explain') {
          if (e.target.isNotEmpty) selected = e.target;
        }
        page = checkTools.contains(e.tool) ? Page.checks : Page.agent;
        seen = session.revision;
      });
      return;
    }
    if (following != id) return;
    if (e.phase == pb.Event_Phase.FAILED ||
        e.phase == pb.Event_Phase.CANCELLED) {
      setState(() => page = Page.agent);
    } else if (e.hasReading() &&
        (selected == null || !session.rows.containsKey(selected))) {
      setState(() => selected = e.reading.id);
    }
    seen = session.revision;
  }

  void go(Page dest, [String? id]) => setState(() {
    following = null;
    if (dest == Page.settings) session.configure();
    page = dest;
    selected = id;
    seen = session.revision;
  });
  Widget side(BuildContext context, bool rail) {
    final c = Theme.of(context).colorScheme;
    final unseen = session.revision > seen && page != Page.agent;
    return Container(
      width: rail ? 78 : 225,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 24),
      decoration: BoxDecoration(
        color: Color.lerp(
          c.surface,
          Theme.of(context).scaffoldBackgroundColor,
          .45,
        ),
        border: Border(right: BorderSide(color: c.outlineVariant)),
      ),
      child: Column(
        children: [
          Row(
            mainAxisAlignment: rail
                ? MainAxisAlignment.center
                : MainAxisAlignment.start,
            children: [
              if (!rail) const SizedBox(width: 11),
              SvgPicture.asset('assets/logo.svg', width: 37),
              if (!rail)
                const Flexible(
                  child: FittedBox(
                    fit: BoxFit.scaleDown,
                    child: Padding(
                      padding: EdgeInsets.only(left: 12),
                      child: Text(
                        'Doctor',
                        style: TextStyle(
                          fontFamily: 'Nunito',
                          fontWeight: FontWeight.w900,
                          fontSize: 29,
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
          const SizedBox(height: 44),
          for (final dest in Page.values) ...[
            if (dest == Page.settings) const Spacer(),
            Padding(
              padding: const EdgeInsets.only(bottom: 7),
              child: Tooltip(
                message: context.t(dest.label),
                child: Material(
                  color: page == dest
                      ? c.primary.withValues(alpha: .12)
                      : Colors.transparent,
                  borderRadius: BorderRadius.circular(11),
                  child: InkWell(
                    borderRadius: BorderRadius.circular(11),
                    onTap: () => go(dest),
                    child: Padding(
                      padding: const EdgeInsets.symmetric(
                        vertical: 14,
                        horizontal: 13,
                      ),
                      child: Row(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Badge(
                            isLabelVisible: dest == Page.agent && unseen,
                            backgroundColor: c.primary,
                            child: Icon(
                              dest.icon,
                              size: 22,
                              color: page == dest
                                  ? c.primary
                                  : c.onSurfaceVariant,
                            ),
                          ),
                          if (!rail) ...[
                            const SizedBox(width: 13),
                            Expanded(
                              child: Text(
                                context.t(dest.label),
                                style: TextStyle(
                                  fontSize: 16,
                                  fontWeight: FontWeight.w700,
                                  color: page == dest
                                      ? c.primary
                                      : c.onSurfaceVariant,
                                ),
                              ),
                            ),
                          ],
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ],
          const Divider(),
          const SizedBox(height: 14),
          Tooltip(
            message: context.t('local'),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Icon(
                  Icons.circle,
                  size: 10,
                  color: session.online ? c.primary : c.error,
                ),
                if (!rail) ...[
                  const SizedBox(width: 10),
                  Flexible(
                    child: Text(
                      session.online
                          ? context.t('connected')
                          : context.t('offline'),
                      style: TextStyle(color: c.onSurfaceVariant),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }

  pb.Event? get operation => following == null
      ? null
      : session.events.where((e) => operationId(e) == following).firstOrNull;
  Widget content() => switch (page) {
    Page.settings => AppearancePage(session),
    Page.overview => Overview(
      session,
      open: (id) => go(Page.checks, id),
      agent: () => go(Page.agent),
      monitor: (id) {
        resource = id;
        go(Page.monitor);
      },
    ),
    Page.checks => Checks(
      session,
      key: ValueKey((following, selected)),
      initial: selected,
      operation: operation,
    ),
    Page.monitor => Monitor(
      session,
      resource,
      (id) => setState(() => resource = id),
      (id) => go(Page.checks, id),
    ),
    Page.agent => Activity(
      session.events,
      key: ValueKey(following),
      focused: following,
      open: (step) => setState(() {
        following = operationId(step);
        selected = step.reading.id;
        page = Page.checks;
      }),
    ),
  };
  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: session,
    builder: (context, _) {
      final dark = Theme.of(context).brightness == Brightness.dark;
      final size = MediaQuery.sizeOf(context);
      // При перетаскивании границы композитор может на кадр дать меньше минимума GTK.
      final w = math.max(620.0, size.width);
      final h = math.max(500.0, size.height);
      return FittedBox(
        fit: BoxFit.scaleDown,
        alignment: Alignment.topLeft,
        child: SizedBox(
          width: w,
          height: h,
          child: Scaffold(
            body: Row(
              children: [
                side(context, w < 1100),
                Expanded(
                  child: Padding(
                    padding: EdgeInsets.symmetric(
                      horizontal: w < 1000 ? 18 : 32,
                      vertical: 24,
                    ),
                    child: Column(
                      children: [
                        Row(
                          children: [
                            Expanded(
                              child: Text(
                                page == Page.agent && operation != null
                                    ? context.t(operation!.tool)
                                    : context.t(page.label),
                                style: heading.copyWith(fontSize: 31),
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                            IconButton(
                              tooltip: followEnabled
                                  ? context.t('unfollow')
                                  : context.t('follow'),
                              onPressed: () => setState(() {
                                followEnabled = !followEnabled;
                                if (!followEnabled) following = null;
                              }),
                              icon: Icon(
                                followEnabled
                                    ? Icons.follow_the_signs
                                    : Icons.do_not_disturb_on_outlined,
                                size: 20,
                              ),
                            ),
                            IconButton(
                              tooltip: context.t('toggle'),
                              onPressed: () => widget.toggle(dark),
                              icon: Icon(
                                dark
                                    ? Icons.light_mode_outlined
                                    : Icons.dark_mode_outlined,
                              ),
                            ),
                            const SizedBox(width: 18),
                            if (page == Page.monitor) ...[
                              if (w > 900) ...[
                                Icon(
                                  Icons.circle,
                                  size: 10,
                                  color: session.paused || !session.online
                                      ? Theme.of(context).colorScheme.tertiary
                                      : Theme.of(context).colorScheme.primary,
                                ),
                                const SizedBox(width: 9),
                                Text(
                                  session.paused
                                      ? context.t('paused')
                                      : session.online
                                      ? context.t('live')
                                      : context.t('offline'),
                                ),
                                const SizedBox(width: 22),
                              ],
                              OutlinedButton.icon(
                                onPressed: session.togglePause,
                                icon: Icon(
                                  session.paused
                                      ? Icons.play_arrow
                                      : Icons.pause,
                                ),
                                label: Text(
                                  session.paused
                                      ? context.t('resume')
                                      : context.t('pause'),
                                ),
                              ),
                            ] else if (page != Page.settings) ...[
                              if (page == Page.agent) ...[
                                CopyInstructions(session),
                                const SizedBox(width: 12),
                              ],
                              ListenableBuilder(
                                listenable: session.diagnostics,
                                builder: (context, _) => FilledButton.icon(
                                  onPressed: session.online && !session.checking
                                      ? () => session.run()
                                      : null,
                                  icon: Icon(
                                    session.checkingAll
                                        ? Icons.hourglass_top
                                        : Icons.play_arrow_rounded,
                                  ),
                                  label: Text(
                                    session.checkingAll
                                        ? context.t('running')
                                        : w < 740
                                        ? context.t('runShort')
                                        : context.t('run'),
                                  ),
                                ),
                              ),
                            ],
                          ],
                        ),
                        const SizedBox(height: 22),
                        if (session.connectionError ?? session.problem
                            case final message?)
                          Padding(
                            padding: const EdgeInsets.only(bottom: 12),
                            child: Text(
                              context.t(message),
                              style: TextStyle(
                                color: Theme.of(context).colorScheme.error,
                              ),
                            ),
                          ),
                        Expanded(
                          child: ListenableBuilder(
                            listenable: Listenable.merge([
                              session.diagnostics,
                              if (page == Page.overview || page == Page.monitor)
                                session.liveUpdates,
                            ]),
                            builder: (_, _) => content(),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    },
  );
}

class Panel extends StatelessWidget {
  const Panel(this.child, {super.key, this.padding = 18, this.border});
  final Widget child;
  final double padding;
  final Color? border;
  @override
  Widget build(BuildContext context) {
    final c = Theme.of(context).colorScheme;
    return Container(
      padding: EdgeInsets.all(padding),
      decoration: BoxDecoration(
        color: c.surface,
        border: Border.all(color: border ?? c.outlineVariant),
        borderRadius: BorderRadius.circular(16),
      ),
      child: Material(
        type: MaterialType.transparency,
        shape: rowShape,
        clipBehavior: Clip.antiAlias,
        child: child,
      ),
    );
  }
}
