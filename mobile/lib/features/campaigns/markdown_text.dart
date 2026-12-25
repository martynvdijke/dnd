import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';

/// A small, dependency-free markdown renderer tuned for campaign notes.
///
/// Supports ATX headings (`#` to `######`), bold, italic, bullet and numbered
/// lists, blockquotes, inline code, fenced code blocks, horizontal rules and
/// paragraphs. Links render as their label and `[[wiki-links]]` lose their
/// brackets so shared notes stay readable without a network round-trip.
class MarkdownText extends StatelessWidget {
  final String data;
  final TextStyle? baseStyle;
  final CrossAxisAlignment crossAxisAlignment;

  const MarkdownText(
    this.data, {
    super.key,
    this.baseStyle,
    this.crossAxisAlignment = CrossAxisAlignment.start,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final base =
        baseStyle ??
        GoogleFonts.lora(fontSize: 14, height: 1.5, color: p.textPrimary);
    final normalized = data.replaceAll('\r\n', '\n').replaceAll('\r', '\n');
    final blocks = _buildBlocks(context, p, base, normalized);
    if (blocks.isEmpty) {
      return Text('', style: base);
    }
    return Column(
      crossAxisAlignment: crossAxisAlignment,
      mainAxisSize: MainAxisSize.min,
      children: blocks,
    );
  }
}

final _headingRe = RegExp(r'^(#{1,6})\s+(.*)$');
final _hrRe = RegExp(r'^\s{0,3}([-*_])(?:\s*\1){2,}\s*$');
final _bulletRe = RegExp(r'^(\s*)[-*+]\s+(.*)$');
final _numberRe = RegExp(r'^(\s*)(\d+)[.)]\s+(.*)$');
final _fenceRe = RegExp(r'^\s*(```|~~~)');

bool _isBlockStart(String line) {
  final trimmed = line.trimLeft();
  return trimmed.isEmpty ||
      _fenceRe.hasMatch(line) ||
      _headingRe.hasMatch(trimmed) ||
      _hrRe.hasMatch(line) ||
      trimmed.startsWith('>') ||
      _bulletRe.hasMatch(line) ||
      _numberRe.hasMatch(line);
}

List<Widget> _buildBlocks(
  BuildContext context,
  VillumPalette p,
  TextStyle base,
  String source,
) {
  final lines = source.split('\n');
  final widgets = <Widget>[];
  var i = 0;
  while (i < lines.length) {
    final line = lines[i];
    final trimmed = line.trim();

    if (trimmed.isEmpty) {
      i++;
      continue;
    }

    // Fenced code block.
    final fence = _fenceRe.firstMatch(line);
    if (fence != null) {
      final marker = fence.group(1)!;
      i++;
      final code = <String>[];
      while (i < lines.length) {
        if (lines[i].trimLeft().startsWith(marker)) {
          i++;
          break;
        }
        code.add(lines[i]);
        i++;
      }
      widgets.add(
        Padding(
          padding: const EdgeInsets.only(bottom: 10),
          child: Container(
            width: double.infinity,
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: p.inset,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: p.border),
            ),
            child: SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              child: Text(
                code.join('\n'),
                style: TextStyle(
                  fontFamily: 'monospace',
                  fontSize: 12.5,
                  height: 1.45,
                  color: p.textPrimary,
                ),
              ),
            ),
          ),
        ),
      );
      continue;
    }

    // Horizontal rule.
    if (_hrRe.hasMatch(line)) {
      widgets.add(
        Container(
          height: 1,
          margin: const EdgeInsets.symmetric(vertical: 10),
          decoration: BoxDecoration(
            gradient: LinearGradient(
              colors: [
                Colors.transparent,
                p.gold.withValues(alpha: 0.35),
                Colors.transparent,
              ],
            ),
          ),
        ),
      );
      i++;
      continue;
    }

    // ATX heading.
    final heading = _headingRe.firstMatch(trimmed);
    if (heading != null) {
      final level = heading.group(1)!.length;
      final text = heading
          .group(2)!
          .trim()
          .replaceFirst(RegExp(r'\s+#+\s*$'), '');
      final size = switch (level) {
        1 => 22.0,
        2 => 19.0,
        3 => 17.0,
        4 => 15.0,
        5 => 14.0,
        _ => 13.0,
      };
      final style = GoogleFonts.cinzel(
        fontSize: size,
        fontWeight: level <= 2 ? FontWeight.w700 : FontWeight.w600,
        height: 1.25,
        color: p.textPrimary,
      );
      widgets.add(
        Padding(
          padding: EdgeInsets.only(top: level <= 2 ? 6 : 2, bottom: 8),
          child: Text.rich(
            TextSpan(style: style, children: _parseInline(text, style, p)),
          ),
        ),
      );
      i++;
      continue;
    }

    // Blockquote.
    if (trimmed.startsWith('>')) {
      final quoted = <String>[];
      while (i < lines.length && lines[i].trimLeft().startsWith('>')) {
        var q = lines[i].trimLeft().substring(1);
        if (q.startsWith(' ')) q = q.substring(1);
        quoted.add(q.trim());
        i++;
      }
      final style = base.copyWith(
        color: p.textSecondary,
        fontStyle: FontStyle.italic,
      );
      widgets.add(
        Container(
          margin: const EdgeInsets.only(bottom: 8),
          padding: const EdgeInsets.only(left: 12, top: 2, bottom: 2),
          decoration: BoxDecoration(
            border: Border(
              left: BorderSide(color: p.gold.withValues(alpha: 0.65), width: 3),
            ),
          ),
          child: Text.rich(
            TextSpan(
              style: style,
              children: _parseInline(quoted.join(' '), style, p),
            ),
          ),
        ),
      );
      continue;
    }

    // Bullet list.
    if (_bulletRe.hasMatch(line)) {
      final rows = <Widget>[];
      while (i < lines.length) {
        final match = _bulletRe.firstMatch(lines[i]);
        if (match == null) break;
        final indent = match.group(1)!.replaceAll('\t', '    ').length;
        final depth = (indent ~/ 2).clamp(0, 4);
        final text = match.group(2)!;
        rows.add(
          Padding(
            padding: const EdgeInsets.only(bottom: 3),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(width: 4.0 + depth * 14),
                Padding(
                  padding: const EdgeInsets.only(top: 1),
                  child: Text('•', style: base.copyWith(color: p.goldLight)),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text.rich(
                    TextSpan(
                      style: base,
                      children: _parseInline(text, base, p),
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
        i++;
      }
      widgets.add(
        Padding(
          padding: const EdgeInsets.only(bottom: 5),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: rows,
          ),
        ),
      );
      continue;
    }

    // Numbered list.
    if (_numberRe.hasMatch(line)) {
      final rows = <Widget>[];
      while (i < lines.length) {
        final match = _numberRe.firstMatch(lines[i]);
        if (match == null) break;
        final indent = match.group(1)!.replaceAll('\t', '    ').length;
        final depth = (indent ~/ 2).clamp(0, 4);
        final number = match.group(2)!;
        final text = match.group(3)!;
        rows.add(
          Padding(
            padding: const EdgeInsets.only(bottom: 3),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  width: 20.0 + depth * 14,
                  child: Text(
                    '$number.',
                    style: base.copyWith(
                      color: p.goldLight,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                const SizedBox(width: 6),
                Expanded(
                  child: Text.rich(
                    TextSpan(
                      style: base,
                      children: _parseInline(text, base, p),
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
        i++;
      }
      widgets.add(
        Padding(
          padding: const EdgeInsets.only(bottom: 5),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: rows,
          ),
        ),
      );
      continue;
    }

    // Paragraph: gather until a blank line or another block starts.
    final paragraph = <String>[trimmed];
    i++;
    while (i < lines.length && !_isBlockStart(lines[i])) {
      paragraph.add(lines[i].trim());
      i++;
    }
    final text = paragraph.join(' ');
    widgets.add(
      Padding(
        padding: const EdgeInsets.only(bottom: 8),
        child: Text.rich(
          TextSpan(style: base, children: _parseInline(text, base, p)),
        ),
      ),
    );
  }
  return widgets;
}

bool _isWordChar(String c) {
  final code = c.codeUnitAt(0);
  return (code >= 48 && code <= 57) ||
      (code >= 65 && code <= 90) ||
      (code >= 97 && code <= 122);
}

int _findClosing(String text, int start, String marker) {
  var i = start;
  while (i < text.length) {
    if (text[i] == '\\') {
      i += 2;
      continue;
    }
    if (text.startsWith(marker, i)) {
      if (marker.length == 1 &&
          (i + 1 < text.length && text[i + 1] == marker)) {
        // Skip a doubled marker when looking for a single-character close.
        i += 2;
        continue;
      }
      if (i > start && text[i - 1] != ' ') {
        return i;
      }
    }
    i++;
  }
  return -1;
}

List<InlineSpan> _parseInline(String text, TextStyle style, VillumPalette p) {
  final spans = <InlineSpan>[];
  final buffer = StringBuffer();

  void flush() {
    if (buffer.isNotEmpty) {
      spans.add(TextSpan(text: buffer.toString(), style: style));
      buffer.clear();
    }
  }

  var i = 0;
  while (i < text.length) {
    final ch = text[i];

    if (ch == '\\' && i + 1 < text.length) {
      buffer.write(text[i + 1]);
      i += 2;
      continue;
    }

    if (ch == '`') {
      final end = text.indexOf('`', i + 1);
      if (end > i + 1) {
        flush();
        spans.add(
          TextSpan(
            text: text.substring(i + 1, end),
            style: style.copyWith(
              fontFamily: 'monospace',
              fontSize: (style.fontSize ?? 14) * 0.9,
              backgroundColor: p.inset,
              color: p.textPrimary,
            ),
          ),
        );
        i = end + 1;
        continue;
      }
    }

    if (ch == '[' && i + 1 < text.length && text[i + 1] == '[') {
      final end = text.indexOf(']]', i + 2);
      if (end > i + 2) {
        flush();
        final inner = text.substring(i + 2, end);
        final pipe = inner.indexOf('|');
        final label = pipe >= 0
            ? inner.substring(pipe + 1).trim()
            : inner.trim();
        if (label.isNotEmpty) {
          spans.add(
            TextSpan(
              text: label,
              style: style.copyWith(
                color: p.goldLight,
                fontWeight: FontWeight.w600,
              ),
            ),
          );
        }
        i = end + 2;
        continue;
      }
    }

    if (ch == '[') {
      final close = text.indexOf(']', i + 1);
      if (close > i + 1 && close + 1 < text.length && text[close + 1] == '(') {
        final urlEnd = text.indexOf(')', close + 2);
        if (urlEnd > close + 1) {
          flush();
          spans.add(
            TextSpan(
              text: text.substring(i + 1, close),
              style: style.copyWith(color: p.goldLight),
            ),
          );
          i = urlEnd + 1;
          continue;
        }
      }
    }

    if (ch == '*' || ch == '_') {
      final isDouble = i + 1 < text.length && text[i + 1] == ch;
      final marker = isDouble ? '$ch$ch' : ch;
      final after = i + marker.length < text.length
          ? text[i + marker.length]
          : '';
      final prev = i > 0 ? text[i - 1] : '';
      final canOpen =
          after.isNotEmpty &&
          after.trim().isNotEmpty &&
          (ch != '_' || prev.isEmpty || !_isWordChar(prev));
      if (canOpen) {
        final close = _findClosing(text, i + marker.length, marker);
        if (close > i + marker.length) {
          final inner = text.substring(i + marker.length, close);
          if (inner.trim().isNotEmpty) {
            flush();
            final innerStyle = isDouble
                ? style.copyWith(fontWeight: FontWeight.w700)
                : style.copyWith(fontStyle: FontStyle.italic);
            spans.addAll(_parseInline(inner, innerStyle, p));
            i = close + marker.length;
            continue;
          }
        }
      }
    }

    buffer.write(ch);
    i++;
  }
  flush();
  return spans;
}
