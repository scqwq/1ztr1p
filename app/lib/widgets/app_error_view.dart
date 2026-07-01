import 'package:flutter/material.dart';
import 'package:f_1ztrip/errors/app_error.dart';
import 'package:f_1ztrip/widgets/app_toast.dart';

class AppErrorView extends StatefulWidget {
  final AppError error;
  final VoidCallback? onRetry;
  final bool showToast;

  const AppErrorView({
    super.key,
    required this.error,
    this.onRetry,
    this.showToast = false,
  });

  @override
  State<AppErrorView> createState() => _AppErrorViewState();
}

class _AppErrorViewState extends State<AppErrorView> {
  String? _lastToastKey;

  @override
  void initState() {
    super.initState();
    _scheduleToast();
  }

  @override
  void didUpdateWidget(covariant AppErrorView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.error.code != widget.error.code ||
        oldWidget.error.rawError != widget.error.rawError) {
      _scheduleToast();
    }
  }

  void _scheduleToast() {
    final toastKey =
        '${widget.error.code}:${identityHashCode(widget.error.rawError)}';
    if (!widget.showToast || _lastToastKey == toastKey) return;
    _lastToastKey = toastKey;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) {
        showErrorToast(context, widget.error);
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;

    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(Icons.error_outline, size: 48, color: colorScheme.error),
            const SizedBox(height: 16),
            Text(
              widget.error.title,
              style: Theme.of(context).textTheme.titleMedium,
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 8),
            Text(
              '请稍后重试。',
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: colorScheme.onSurfaceVariant,
              ),
              textAlign: TextAlign.center,
            ),
            if (widget.onRetry != null) ...[
              const SizedBox(height: 16),
              FilledButton.icon(
                onPressed: widget.onRetry,
                icon: const Icon(Icons.refresh),
                label: const Text('重试'),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
