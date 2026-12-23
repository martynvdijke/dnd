import 'package:flutter/material.dart';

/// Shared confirmation dialog for destructive (and other confirm) actions.
///
/// Resolves `true` only when the user taps the confirm action. Tapping cancel,
/// the barrier, or the system back button resolves `false`. Destructive
/// confirmations use the theme error colour so the accept action reads as
/// dangerous in both the leather and parchment palettes.
///
/// [backgroundColor] and [foregroundColor] are optional overrides for screens
/// with a deliberate monochrome look (the ink scanner). When [foregroundColor]
/// is supplied, the confirm action uses it as its fill and the dialog
/// background (or the palette surface) as its label colour.
Future<bool> showVillumConfirmDialog(
  BuildContext context, {
  required String title,
  required String message,
  String confirmLabel = 'Confirm',
  String cancelLabel = 'Cancel',
  bool destructive = true,
  Key? confirmKey,
  Key? cancelKey,
  Color? backgroundColor,
  Color? foregroundColor,
}) async {
  final scheme = Theme.of(context).colorScheme;
  final monochrome = foregroundColor != null;
  final confirmBackground = monochrome
      ? foregroundColor
      : destructive
      ? scheme.error
      : null;
  final confirmForeground = monochrome
      ? (backgroundColor ?? scheme.surface)
      : destructive
      ? scheme.onError
      : null;

  final confirmed = await showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      backgroundColor: backgroundColor,
      title: Text(
        title,
        style: foregroundColor == null
            ? null
            : TextStyle(color: foregroundColor),
      ),
      content: Text(
        message,
        style: foregroundColor == null
            ? null
            : TextStyle(color: foregroundColor),
      ),
      actions: [
        TextButton(
          key: cancelKey,
          style: TextButton.styleFrom(
            minimumSize: const Size(48, 48),
            foregroundColor: foregroundColor,
          ),
          onPressed: () => Navigator.of(ctx).pop(false),
          child: Text(cancelLabel),
        ),
        FilledButton(
          key: confirmKey,
          style: FilledButton.styleFrom(
            minimumSize: const Size(48, 48),
            backgroundColor: confirmBackground,
            foregroundColor: confirmForeground,
          ),
          onPressed: () => Navigator.of(ctx).pop(true),
          child: Text(confirmLabel),
        ),
      ],
    ),
  );
  return confirmed ?? false;
}
