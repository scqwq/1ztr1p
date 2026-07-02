String? formatDisplayDateTime(DateTime? value) {
  if (value == null) return null;
  final local = value.toLocal();
  String two(int input) => input.toString().padLeft(2, '0');
  return '${local.year}年${two(local.month)}月${two(local.day)}日 '
      '${two(local.hour)}:${two(local.minute)}';
}

String? formatDisplayDateTimeText(Object? value) {
  if (value == null) return null;
  final text = value.toString();
  if (text.isEmpty) return null;
  final parsed = DateTime.tryParse(text);
  if (parsed != null) {
    return formatDisplayDateTime(parsed);
  }
  return text;
}
