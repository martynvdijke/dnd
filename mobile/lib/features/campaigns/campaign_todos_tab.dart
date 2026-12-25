import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/providers.dart';
import '../../data/api/campaign_api.dart';
import '../../data/models/campaign_hub.dart';
import '../shared/confirm_dialog.dart';
import '../shared/states.dart';
import 'campaign_feedback.dart';

bool _todoOverdue(CampaignTodo todo) {
  if (todo.isDone || todo.dueDate.isEmpty) return false;
  final parsed = DateTime.tryParse(todo.dueDate);
  if (parsed == null) return false;
  final now = DateTime.now();
  final today = DateTime(now.year, now.month, now.day);
  return parsed.isBefore(today);
}

/// Compact, actionable checklist for the campaign's shared todos.
class CampaignTodosTab extends ConsumerStatefulWidget {
  final int campaignId;
  const CampaignTodosTab({super.key, required this.campaignId});

  @override
  ConsumerState<CampaignTodosTab> createState() => _CampaignTodosTabState();
}

class _CampaignTodosTabState extends ConsumerState<CampaignTodosTab> {
  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));

  List<CampaignTodo> _todos = const [];
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final list = await _api.todos(widget.campaignId);
      if (!mounted) return;
      setState(() {
        _todos = _sorted(list);
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = campaignErrorMessage(e);
        _loading = false;
      });
    }
  }

  List<CampaignTodo> _sorted(List<CampaignTodo> list) {
    final sorted = [...list];
    sorted.sort((a, b) {
      final byOrder = a.sortOrder.compareTo(b.sortOrder);
      if (byOrder != 0) return byOrder;
      return a.id.compareTo(b.id);
    });
    return sorted;
  }

  Future<void> _mutate(Future<void> Function() action) async {
    try {
      await action();
      if (!mounted) return;
      await _load();
    } catch (e) {
      if (mounted) showCampaignError(context, e);
    }
  }

  Future<void> _addTodo() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => const _TodoDialog(),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.createTodo(widget.campaignId, body);
    });
  }

  Future<void> _editTodo(CampaignTodo todo) async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => _TodoDialog(initial: todo),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.updateTodo(todo.id, body);
    });
  }

  Future<void> _toggleTodo(CampaignTodo todo) async {
    await _mutate(() async {
      await _api.updateTodo(todo.id, {'is_done': !todo.isDone});
    });
  }

  Future<void> _deleteTodo(CampaignTodo todo) async {
    final ok = await showVillumConfirmDialog(
      context,
      title: 'Delete todo?',
      message: 'Delete "${todo.title}"? This cannot be undone.',
      confirmLabel: 'Delete',
      confirmKey: const Key('confirm-delete'),
    );
    if (!ok) return;
    await _mutate(() async {
      await _api.deleteTodo(todo.id);
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final done = _todos.where((t) => t.isDone).length;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Campaign todos',
                      style: GoogleFonts.cinzel(
                        fontSize: 15,
                        fontWeight: FontWeight.w700,
                        color: p.textPrimary,
                      ),
                    ),
                    if (_todos.isNotEmpty)
                      Padding(
                        padding: const EdgeInsets.only(top: 2),
                        child: Text(
                          '$done of ${_todos.length} done',
                          style: GoogleFonts.lora(
                            fontSize: 12,
                            color: p.textSecondary,
                          ),
                        ),
                      ),
                  ],
                ),
              ),
              FilledButton.icon(
                key: const Key('add-todo-button'),
                onPressed: _addTodo,
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Add todo'),
                style: FilledButton.styleFrom(
                  minimumSize: const Size(48, 40),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 8,
                  ),
                ),
              ),
            ],
          ),
        ),
        Expanded(
          child: _loading
              ? const LoadingState(message: 'Loading todos…')
              : _error != null
              ? ErrorState(message: _error!, onRetry: _load)
              : _todos.isEmpty
              ? const EmptyState(
                  icon: Icons.checklist_outlined,
                  title: 'No todos',
                  subtitle: 'Add a todo to plan the next steps for the party.',
                )
              : ListView.builder(
                  padding: const EdgeInsets.only(top: 4, bottom: 28),
                  itemCount: _todos.length,
                  itemBuilder: (context, i) {
                    final todo = _todos[i];
                    return _TodoCard(
                      key: Key('todo-card-${todo.id}'),
                      todo: todo,
                      onToggle: () => _toggleTodo(todo),
                      onEdit: () => _editTodo(todo),
                      onDelete: () => _deleteTodo(todo),
                    );
                  },
                ),
        ),
      ],
    );
  }
}

class _TodoCard extends StatelessWidget {
  final CampaignTodo todo;
  final VoidCallback onToggle;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  const _TodoCard({
    super.key,
    required this.todo,
    required this.onToggle,
    required this.onEdit,
    required this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final done = todo.isDone;
    final overdue = _todoOverdue(todo);
    final titleColor = done ? p.textSecondary : p.textPrimary;
    return Card(
      margin: const EdgeInsets.fromLTRB(12, 4, 12, 4),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 6, 4, 6),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Checkbox(
              key: Key('todo-check-${todo.id}'),
              value: done,
              onChanged: (_) => onToggle(),
              visualDensity: VisualDensity.compact,
            ),
            Expanded(
              child: Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      todo.title,
                      style: GoogleFonts.lora(
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                        color: titleColor,
                        decoration: done
                            ? TextDecoration.lineThrough
                            : TextDecoration.none,
                        decorationColor: p.textSecondary,
                      ),
                    ),
                    if (todo.notes.isNotEmpty) ...[
                      const SizedBox(height: 3),
                      Text(
                        todo.notes,
                        style: GoogleFonts.lora(
                          fontSize: 12.5,
                          height: 1.35,
                          color: p.textSecondary,
                        ),
                      ),
                    ],
                    if (todo.dueDate.isNotEmpty) ...[
                      const SizedBox(height: 4),
                      Row(
                        children: [
                          Icon(
                            Icons.event_outlined,
                            size: 13,
                            color: overdue ? p.hpDying : p.textSecondary,
                          ),
                          const SizedBox(width: 4),
                          Text(
                            overdue
                                ? 'Due ${todo.dueDate} · Overdue'
                                : 'Due ${todo.dueDate}',
                            key: Key('todo-due-${todo.id}'),
                            style: GoogleFonts.lora(
                              fontSize: 11.5,
                              fontWeight: overdue
                                  ? FontWeight.w700
                                  : FontWeight.w400,
                              color: overdue ? p.hpDying : p.textSecondary,
                            ),
                          ),
                        ],
                      ),
                    ],
                  ],
                ),
              ),
            ),
            Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                IconButton(
                  key: Key('todo-edit-${todo.id}'),
                  tooltip: 'Edit todo',
                  padding: EdgeInsets.zero,
                  constraints: const BoxConstraints.tightFor(
                    width: 36,
                    height: 36,
                  ),
                  iconSize: 18,
                  icon: Icon(Icons.edit_outlined, color: p.textSecondary),
                  onPressed: onEdit,
                ),
                IconButton(
                  key: Key('todo-delete-${todo.id}'),
                  tooltip: 'Delete todo',
                  padding: EdgeInsets.zero,
                  constraints: const BoxConstraints.tightFor(
                    width: 36,
                    height: 36,
                  ),
                  iconSize: 18,
                  icon: Icon(Icons.delete_outline, color: p.hpDying),
                  onPressed: onDelete,
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _TodoDialog extends StatefulWidget {
  final CampaignTodo? initial;
  const _TodoDialog({this.initial});

  @override
  State<_TodoDialog> createState() => _TodoDialogState();
}

class _TodoDialogState extends State<_TodoDialog> {
  late final TextEditingController _title;
  late final TextEditingController _notes;
  late final TextEditingController _dueDate;
  String? _titleError;

  @override
  void initState() {
    super.initState();
    final i = widget.initial;
    _title = TextEditingController(text: i?.title ?? '');
    _notes = TextEditingController(text: i?.notes ?? '');
    _dueDate = TextEditingController(text: i?.dueDate ?? '');
  }

  @override
  void dispose() {
    _title.dispose();
    _notes.dispose();
    _dueDate.dispose();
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
      'notes': _notes.text.trim(),
      'due_date': _dueDate.text.trim(),
    });
  }

  @override
  Widget build(BuildContext context) {
    final isEdit = widget.initial != null;
    return AlertDialog(
      title: Text(isEdit ? 'Edit todo' : 'Add todo'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              key: const Key('todo-title-field'),
              controller: _title,
              textInputAction: TextInputAction.next,
              decoration: InputDecoration(
                labelText: 'Title',
                errorText: _titleError,
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('todo-notes-field'),
              controller: _notes,
              maxLines: 3,
              decoration: const InputDecoration(labelText: 'Notes'),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('todo-due-date-field'),
              controller: _dueDate,
              decoration: const InputDecoration(
                labelText: 'Due date (YYYY-MM-DD)',
              ),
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
          key: const Key('todo-save'),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}
