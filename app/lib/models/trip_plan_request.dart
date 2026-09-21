class TripPlanRequest {
  final String dest;
  final String startDate;
  final String endDate;
  final List<String> preferences;
  final String notes;
  final String? conversationId;

  const TripPlanRequest({
    required this.dest,
    this.startDate = '',
    this.endDate = '',
    this.preferences = const [],
    this.notes = '',
    this.conversationId,
  });

  Map<String, Object?> toJson() => {
    'dest': dest,
    if (startDate.isNotEmpty) 'start_date': startDate,
    if (endDate.isNotEmpty) 'end_date': endDate,
    if (preferences.isNotEmpty) 'preferences': preferences,
    if (notes.isNotEmpty) 'notes': notes,
    if (conversationId != null && conversationId!.isNotEmpty)
      'conversation_id': conversationId,
  };
}
