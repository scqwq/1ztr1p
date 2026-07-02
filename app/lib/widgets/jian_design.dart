import 'package:f_1ztrip/widgets/travel_ui.dart';
import 'package:flutter/material.dart';
import 'package:gap/gap.dart';

class JianPalette {
  static const sky = Color(0xff2a94ff);
  static const cyan = Color(0xff35d5d0);
  static const teal = Color(0xff44d9bc);
  static const ink = Color(0xff11263f);
  static const muted = Color(0xff73859a);
  static const line = Color(0xffdceaf8);
  static const canvas = Color(0xfff3f8ff);
  static const card = Colors.white;
  static const badgeBlue = Color(0xffe7f2ff);
  static const badgeGreen = Color(0xffe7f8ef);
  static const badgeOrange = Color(0xfffff1e3);
}

const jianHeroGradient = LinearGradient(
  begin: Alignment.topLeft,
  end: Alignment.bottomRight,
  colors: [JianPalette.teal, JianPalette.cyan, JianPalette.sky],
);

BoxDecoration jianCardDecoration({
  double radius = 28,
  Color color = JianPalette.card,
  EdgeInsetsGeometry? borderPadding,
}) {
  return BoxDecoration(
    color: color,
    borderRadius: BorderRadius.circular(radius),
    border: borderPadding == null
        ? null
        : Border.all(color: JianPalette.line.withValues(alpha: 0.72)),
    boxShadow: const [
      BoxShadow(
        color: Color(0x140E2A47),
        blurRadius: 36,
        offset: Offset(0, 16),
      ),
    ],
  );
}

class JianGradientShell extends StatelessWidget {
  final Widget child;
  final double height;
  final Widget? overlay;

  const JianGradientShell({
    super.key,
    required this.child,
    this.height = 250,
    this.overlay,
  });

  @override
  Widget build(BuildContext context) {
    return Stack(
      children: [
        Positioned(
          left: 0,
          right: 0,
          top: 0,
          child: SizedBox(
            height: height,
            child: DecoratedBox(
              decoration: const BoxDecoration(gradient: jianHeroGradient),
              child: Stack(
                children: [
                  Positioned(
                    right: -12,
                    top: 36,
                    child: Opacity(
                      opacity: 0.9,
                      child: SizedBox(
                        width: 250,
                        height: 150,
                        child: Image.asset(
                          'assets/images/west_lake_hangzhou.jpg',
                          fit: BoxFit.cover,
                        ),
                      ),
                    ),
                  ),
                  Positioned(
                    right: 84,
                    top: 40,
                    child: Transform.rotate(
                      angle: 0.26,
                      child: const Icon(
                        Icons.flight_rounded,
                        color: Colors.white70,
                        size: 40,
                      ),
                    ),
                  ),
                  Positioned(
                    right: 136,
                    top: 74,
                    child: SizedBox(
                      width: 86,
                      child: Divider(
                        color: Colors.white.withValues(alpha: 0.7),
                        thickness: 2,
                      ),
                    ),
                  ),
                  if (overlay != null) Positioned.fill(child: overlay!),
                ],
              ),
            ),
          ),
        ),
        child,
      ],
    );
  }
}

class JianSearchPill extends StatelessWidget {
  final String hint;
  final VoidCallback? onTap;
  final Widget? trailing;
  final TextEditingController? controller;
  final bool readOnly;
  final ValueChanged<String>? onChanged;

  const JianSearchPill({
    super.key,
    required this.hint,
    this.onTap,
    this.trailing,
    this.controller,
    this.readOnly = true,
    this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    final field = TextField(
      controller: controller,
      readOnly: readOnly,
      onChanged: onChanged,
      style: Theme.of(context).textTheme.titleMedium?.copyWith(
        color: JianPalette.ink,
        fontWeight: FontWeight.w700,
      ),
      decoration: InputDecoration(
        hintText: hint,
        hintStyle: Theme.of(context).textTheme.titleMedium?.copyWith(
          color: JianPalette.muted.withValues(alpha: 0.72),
          fontWeight: FontWeight.w600,
        ),
        prefixIcon: const Icon(Icons.search_rounded, color: JianPalette.muted),
        suffixIcon: trailing,
        filled: true,
        fillColor: Colors.white,
        contentPadding: const EdgeInsets.symmetric(
          horizontal: 18,
          vertical: 18,
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(999),
          borderSide: BorderSide.none,
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(999),
          borderSide: BorderSide.none,
        ),
      ),
    );
    if (onTap == null && readOnly == false) return field;
    return GestureDetector(
      onTap: onTap,
      behavior: HitTestBehavior.opaque,
      child: AbsorbPointer(absorbing: onTap != null, child: field),
    );
  }
}

class JianSectionCard extends StatelessWidget {
  final Widget child;
  final EdgeInsetsGeometry padding;
  final double radius;
  final Color color;

  const JianSectionCard({
    super.key,
    required this.child,
    this.padding = const EdgeInsets.all(18),
    this.radius = 28,
    this.color = Colors.white,
  });

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: jianCardDecoration(radius: radius, color: color),
      child: Padding(padding: padding, child: child),
    );
  }
}

class JianSectionHeader extends StatelessWidget {
  final String title;
  final String? actionLabel;
  final VoidCallback? onActionTap;

  const JianSectionHeader({
    super.key,
    required this.title,
    this.actionLabel,
    this.onActionTap,
  });

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Text(
          title,
          style: Theme.of(context).textTheme.headlineSmall?.copyWith(
            color: JianPalette.ink,
            fontWeight: FontWeight.w900,
          ),
        ),
        const Spacer(),
        if (actionLabel != null)
          TextButton(
            onPressed: onActionTap,
            style: TextButton.styleFrom(foregroundColor: JianPalette.muted),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(actionLabel!),
                const Icon(Icons.chevron_right_rounded),
              ],
            ),
          ),
      ],
    );
  }
}

class JianBadge extends StatelessWidget {
  final String label;
  final Color backgroundColor;
  final Color foregroundColor;

  const JianBadge({
    super.key,
    required this.label,
    this.backgroundColor = JianPalette.badgeBlue,
    this.foregroundColor = JianPalette.sky,
  });

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: backgroundColor,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
        child: Text(
          label,
          style: Theme.of(context).textTheme.labelMedium?.copyWith(
            color: foregroundColor,
            fontWeight: FontWeight.w800,
          ),
        ),
      ),
    );
  }
}

class JianChip extends StatelessWidget {
  final String label;
  final bool selected;
  final VoidCallback? onTap;
  final IconData? icon;

  const JianChip({
    super.key,
    required this.label,
    this.selected = false,
    this.onTap,
    this.icon,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      borderRadius: BorderRadius.circular(999),
      onTap: onTap,
      child: Ink(
        decoration: BoxDecoration(
          color: selected ? Colors.white : Colors.white.withValues(alpha: 0.78),
          borderRadius: BorderRadius.circular(999),
          border: Border.all(
            color: selected ? JianPalette.sky : Colors.transparent,
            width: 1.2,
          ),
          boxShadow: selected
              ? const [
                  BoxShadow(
                    color: Color(0x140E2A47),
                    blurRadius: 18,
                    offset: Offset(0, 8),
                  ),
                ]
              : null,
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (icon != null) ...[
                Icon(
                  icon,
                  size: 18,
                  color: selected ? JianPalette.sky : JianPalette.muted,
                ),
                const Gap(6),
              ],
              Text(
                label,
                style: Theme.of(context).textTheme.titleSmall?.copyWith(
                  color: selected ? JianPalette.sky : JianPalette.ink,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class Jian3dIconTile extends StatelessWidget {
  final String assetPath;
  final String label;
  final VoidCallback? onTap;

  const Jian3dIconTile({
    super.key,
    required this.assetPath,
    required this.label,
    this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(20),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 6, horizontal: 4),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 54,
              height: 54,
              decoration: BoxDecoration(
                color: JianPalette.canvas,
                borderRadius: BorderRadius.circular(18),
              ),
              alignment: Alignment.center,
              child: Image.asset(assetPath, width: 34, height: 34),
            ),
            const Gap(10),
            Text(
              label,
              textAlign: TextAlign.center,
              style: Theme.of(context).textTheme.titleSmall?.copyWith(
                color: JianPalette.ink,
                fontWeight: FontWeight.w700,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class JianBottomBar extends StatelessWidget {
  final List<Widget> children;

  const JianBottomBar({super.key, required this.children});

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      top: false,
      child: Container(
        margin: const EdgeInsets.fromLTRB(16, 0, 16, 12),
        padding: const EdgeInsets.all(14),
        decoration: jianCardDecoration(radius: 30),
        child: Row(children: children),
      ),
    );
  }
}

class JianPrimaryButton extends StatelessWidget {
  final String label;
  final VoidCallback? onPressed;
  final IconData? icon;
  final EdgeInsetsGeometry? padding;

  const JianPrimaryButton({
    super.key,
    required this.label,
    this.onPressed,
    this.icon,
    this.padding,
  });

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        gradient: jianHeroGradient,
        borderRadius: BorderRadius.circular(999),
      ),
      child: FilledButton.icon(
        onPressed: onPressed,
        icon: icon == null ? const SizedBox.shrink() : Icon(icon),
        label: Text(label),
        style: FilledButton.styleFrom(
          backgroundColor: Colors.transparent,
          shadowColor: Colors.transparent,
          foregroundColor: Colors.white,
          padding:
              padding ??
              const EdgeInsets.symmetric(horizontal: 22, vertical: 16),
          shape: const StadiumBorder(),
          textStyle: Theme.of(context).textTheme.titleMedium?.copyWith(
            fontWeight: FontWeight.w800,
          ),
        ),
      ),
    );
  }
}

class JianImageCard extends StatelessWidget {
  final String imageAsset;
  final String title;
  final String subtitle;
  final String? footer;
  final String? badge;
  final VoidCallback? onTap;
  final double height;

  const JianImageCard({
    super.key,
    required this.imageAsset,
    required this.title,
    required this.subtitle,
    this.footer,
    this.badge,
    this.onTap,
    this.height = 180,
  });

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(24),
      child: Ink(
        decoration: jianCardDecoration(radius: 24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Stack(
              children: [
                ClipRRect(
                  borderRadius: const BorderRadius.vertical(
                    top: Radius.circular(24),
                  ),
                  child: TravelPhotoImage(
                    photo: TravelPhoto(
                      assetPath: imageAsset,
                      label: title,
                      sourceUrl: '',
                    ),
                    height: height,
                    borderRadius: 24,
                  ),
                ),
                if (badge != null)
                  Positioned(
                    left: 12,
                    top: 12,
                    child: JianBadge(label: badge!),
                  ),
              ],
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      color: JianPalette.ink,
                      fontWeight: FontWeight.w900,
                    ),
                  ),
                  const Gap(4),
                  Text(
                    subtitle,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: JianPalette.muted,
                      height: 1.4,
                    ),
                  ),
                  if (footer != null) ...[
                    const Gap(8),
                    Text(
                      footer!,
                      style: Theme.of(context).textTheme.labelLarge?.copyWith(
                        color: JianPalette.sky,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
