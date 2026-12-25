import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/providers.dart';
import '../../data/api/campaign_api.dart';
import '../../data/models/campaign_hub.dart';
import '../shared/badge.dart';
import '../shared/confirm_dialog.dart';
import 'campaign_feedback.dart';
import 'markdown_text.dart';

String _shortDate(String? raw) {
  if (raw == null || raw.isEmpty) return '';
  final t = raw.indexOf('T');
  final value = t > 0 ? raw.substring(0, t) : raw;
  return value.trim();
}

/// Create/edit dialog for a campaign wiki page.
class WikiPageDialog extends StatefulWidget {
  final bool isDm;
  final WikiPage? initial;
  const WikiPageDialog({super.key, required this.isDm, this.initial});

  @override
  State<WikiPageDialog> createState() => _WikiPageDialogState();
}

class _WikiPageDialogState extends State<WikiPageDialog> {
  late final TextEditingController _title;
  late final TextEditingController _content;
  late String _visibility;
  String? _titleError;

  @override
  void initState() {
    super.initState();
    final i = widget.initial;
    _title = TextEditingController(text: i?.title ?? '');
    _content = TextEditingController(text: i?.content ?? '');
    _visibility = i != null && i.isDmOnly && widget.isDm ? 'dm-only' : 'public';
  }

  @override
  void dispose() {
    _title.dispose();
    _content.dispose();
    super.dispose();
  }

  void _save() {
    final title = _title.text.trim();
    if (title.isEmpty) {
      setState(() => _titleError = 'Title is required');
      return;
    }
    Navigator.of(context).pop(<String, dynamic>{
      'title': title,
      'content': _content.text.trim(),
      'visibility': widget.isDm ? _visibility : 'public',
      'tags': widget.initial?.tags ?? '',
      'sort_order': widget.initial?.sortOrder ?? 0,
      'parent_id': widget.initial?.parentId,
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final isEdit = widget.initial != null;
    return AlertDialog(
      title: Text(isEdit ? 'Edit wiki page' : 'New wiki page'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              key: const Key('wiki-title-field'),
              controller: _title,
              textInputAction: TextInputAction.next,
              decoration: InputDecoration(
                labelText: 'Title',
                errorText: _titleError,
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('wiki-content-field'),
              controller: _content,
              minLines: 5,
              maxLines: 10,
              keyboardType: TextInputType.multiline,
              decoration: const InputDecoration(
                labelText: 'Markdown content',
                alignLabelWithHint: true,
              ),
            ),
            const SizedBox(height: 12),
            Text(
              'Visibility',
              style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                ChoiceChip(
                  key: const Key('wiki-visibility-public'),
                  label: const Text('Public'),
                  selected: _visibility == 'public',
                  onSelected: (_) => setState(() => _visibility = 'public'),
                ),
                if (widget.isDm)
                  ChoiceChip(
                    key: const Key('wiki-visibility-dm'),
                    label: const Text('DM only'),
                    selected: _visibility == 'dm-only',
                    onSelected: (_) => setState(() => _visibility = 'dm-only'),
                  ),
              ],
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('wiki-save'),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}

/// Full-page markdown reader for one wiki page, with edit and delete actions.
class WikiPageViewScreen extends ConsumerStatefulWidget {
  final int campaignId;
  final WikiPage page;
  final bool isDm;
  final Future<void> Function()? onChanged;
  const WikiPageViewScreen({
    super.key,
    required this.campaignId,
    required this.page,
    required this.isDm,
    this.onChanged,
  });

  @override
  ConsumerState<WikiPageViewScreen> createState() => _WikiPageViewScreenState();
}

class _WikiPageViewScreenState extends ConsumerState<WikiPageViewScreen> {
  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));

  late WikiPage _page;

  @override
  void initState() {
    super.initState();
    _page = widget.page;
    _refreshPage();
  }

  Future<void> _refreshPage() async {
    try {
      final fresh = await _api.wikiPage(widget.page.id);
      if (!mounted) return;
      if (fresh.id != 0) {
        setState(() => _page = fresh);
      }
    } catch (_) {
      // The list payload already carried the content; a failed refresh keeps it.
    }
  }

  bool get _canManage => !_page.isDmOnly || widget.isDm;

  Future<void> _edit() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => WikiPageDialog(isDm: widget.isDm, initial: _page),
    );
    if (body == null) return;
    try {
      await _api.updateWikiPage(_page.id, body);
      if (!mounted) return;
      setState(() {
        _page = WikiPage.fromJson({..._page.toJson(), ...body});
      });
      await widget.onChanged?.call();
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(const SnackBar(content: Text('Wiki page saved')));
      }
    } catch (e) {
      if (mounted) showCampaignError(context, e);
    }
  }

  Future<void> _delete() async {
    final ok = await showVillumConfirmDialog(
      context,
      title: 'Delete wiki page?',
      message: 'Delete "${_page.title}"? This cannot be undone.',
      confirmLabel: 'Delete',
      confirmKey: const Key('confirm-delete'),
    );
    if (!ok) return;
    try {
      await _api.deleteWikiPage(_page.id);
      await widget.onChanged?.call();
      if (mounted) Navigator.of(context).pop();
    } catch (e) {
      if (mounted) showCampaignError(context, e);
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final page = _page;
    final updated = _shortDate(page.updatedAt);
    final tags = page.tags.trim();
    final showTags = tags.isNotEmpty && tags != '[]';

    return Scaffold(
      backgroundColor: p.background,
      appBar: AppBar(
        title: Text(
          'Wiki',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
        actions: [
          if (_canManage)
            IconButton(
              key: const Key('wiki-edit-button'),
              icon: const Icon(Icons.edit_outlined),
              tooltip: 'Edit page',
              onPressed: _edit,
            ),
          if (_canManage)
            IconButton(
              key: const Key('wiki-delete-button'),
              icon: Icon(Icons.delete_outline, color: p.hpDying),
              tooltip: 'Delete page',
              onPressed: _delete,
            ),
        ],
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 32),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              page.title,
              style: GoogleFonts.cinzel(
                fontSize: 22,
                fontWeight: FontWeight.w700,
                height: 1.25,
                color: p.textPrimary,
              ),
            ),
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              runSpacing: 6,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                StatusBadge(
                  label: page.isDmOnly ? 'DM only' : 'Public',
                  color: page.isDmOnly ? p.hpBloodied : p.goldLight,
                ),
                if (updated.isNotEmpty)
                  Text(
                    'Updated $updated',
                    style: GoogleFonts.lora(
                      fontSize: 11,
                      color: p.textSecondary,
                    ),
                  ),
              ],
            ),
            if (showTags) ...[
              const SizedBox(height: 8),
              Row(
                children: [
                  Icon(Icons.label_outline, size: 14, color: p.goldLight),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      tags,
                      style: GoogleFonts.lora(
                        fontSize: 12,
                        color: p.textSecondary,
                      ),
                    ),
                  ),
                ],
              ),
            ],
            const SizedBox(height: 14),
            Card(
              margin: EdgeInsets.zero,
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: SizedBox(
                  width: double.infinity,
                  child: page.content.trim().isEmpty
                      ? Text(
                          'This page is empty.',
                          style: GoogleFonts.lora(
                            fontSize: 13,
                            fontStyle: FontStyle.italic,
                            color: p.textSecondary,
                          ),
                        )
                      : MarkdownText(page.content),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
