import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:dnd/features/campaigns/markdown_text.dart';

import '../helpers/pump.dart';

Future<void> _pumpMarkdown(WidgetTester tester, String markdown) async {
  disableGoogleFonts();
  await tester.pumpWidget(
    MaterialApp(
      theme: testTheme(),
      home: Scaffold(
        body: SingleChildScrollView(child: MarkdownText(markdown)),
      ),
    ),
  );
  await tester.pump();
}

List<TextSpan> _allSpans(InlineSpan span) {
  final out = <TextSpan>[];
  if (span is TextSpan) {
    out.add(span);
    for (final child in span.children ?? const <InlineSpan>[]) {
      out.addAll(_allSpans(child));
    }
  }
  return out;
}

TextSpan? _spanWithText(WidgetTester tester, String plain, String fragment) {
  final widget = tester.widget<Text>(find.textContaining(plain).first);
  final root = widget.textSpan;
  if (root == null) return null;
  for (final span in _allSpans(root)) {
    if (span.text == fragment) return span;
  }
  return null;
}

void main() {
  testWidgets('renders headings, paragraphs, bold, italic and inline code', (
    tester,
  ) async {
    await _pumpMarkdown(tester, '''# Session One

## Rumours

The party met **Strahd** in *Barovia* while casting `fireball` under a _pale moon_.
''');

    expect(find.text('Session One'), findsOneWidget);
    expect(find.text('Rumours'), findsOneWidget);
    expect(
      find.textContaining(
        'The party met Strahd in Barovia',
        findRichText: true,
      ),
      findsOneWidget,
    );

    final bold = _spanWithText(tester, 'The party met Strahd', 'Strahd');
    expect(bold?.style?.fontWeight, FontWeight.w700);

    final italic = _spanWithText(tester, 'The party met Strahd', 'Barovia');
    expect(italic?.style?.fontStyle, FontStyle.italic);

    final code = _spanWithText(tester, 'The party met Strahd', 'fireball');
    expect(code?.style?.fontFamily, 'monospace');

    final underscoreItalic = _spanWithText(
      tester,
      'The party met Strahd',
      'pale moon',
    );
    expect(underscoreItalic?.style?.fontStyle, FontStyle.italic);
  });

  testWidgets('renders bullet lists, numbered lists and blockquotes', (
    tester,
  ) async {
    await _pumpMarkdown(tester, '''- Find the relic
- Ask the abbot

1. Enter the abbey
2. Light a candle

> Beware the night
''');

    expect(find.text('•'), findsNWidgets(2));
    expect(
      find.textContaining('Find the relic', findRichText: true),
      findsOneWidget,
    );
    expect(
      find.textContaining('Ask the abbot', findRichText: true),
      findsOneWidget,
    );
    expect(find.text('1.'), findsOneWidget);
    expect(find.text('2.'), findsOneWidget);
    expect(
      find.textContaining('Enter the abbey', findRichText: true),
      findsOneWidget,
    );
    expect(
      find.textContaining('Beware the night', findRichText: true),
      findsOneWidget,
    );
  });

  testWidgets('renders fenced code blocks, horizontal rules and wiki links', (
    tester,
  ) async {
    await _pumpMarkdown(tester, '''See [[Vallaki|the town]] and [[Barovia]] or [the abbey](https://example.com).

---
```
final x = 1;
final y = 2;
```
''');

    expect(find.textContaining('[['), findsNothing);
    expect(find.textContaining(']]'), findsNothing);
    expect(find.textContaining('the town', findRichText: true), findsOneWidget);
    expect(find.textContaining('Barovia', findRichText: true), findsOneWidget);
    expect(
      find.textContaining('the abbey', findRichText: true),
      findsOneWidget,
    );
    expect(find.textContaining('https://example.com'), findsNothing);
    expect(find.text('final x = 1;\nfinal y = 2;'), findsOneWidget);
  });

  testWidgets('leaves snake_case words and plain paragraphs intact', (
    tester,
  ) async {
    await _pumpMarkdown(tester, 'Use snake_case names and **bold text** here.');

    expect(
      find.textContaining('snake_case names', findRichText: true),
      findsOneWidget,
    );
    final bold = _spanWithText(tester, 'Use snake_case names', 'bold text');
    expect(bold?.style?.fontWeight, FontWeight.w700);
  });

  testWidgets('renders an empty string without throwing', (tester) async {
    await _pumpMarkdown(tester, '');
    expect(find.byType(MarkdownText), findsOneWidget);
  });
}
