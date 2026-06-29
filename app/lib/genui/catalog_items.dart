import 'package:flutter/material.dart';
import 'package:json_schema_builder/json_schema_builder.dart';
import 'package:genui/genui.dart';

final _ticketCardSchema = ObjectSchema(
  properties: {
    'trainNumber': Schema.string(description: 'Train number, e.g. G1234'),
    'departure': Schema.string(description: 'Departure station name'),
    'arrival': Schema.string(description: 'Arrival station name'),
    'departureTime': Schema.string(description: 'Departure time'),
    'arrivalTime': Schema.string(description: 'Arrival time'),
    'duration': Schema.string(description: 'Trip duration'),
    'price': Schema.string(description: 'Ticket price'),
    'seatsAvailable': Schema.string(
      description: 'Available seat types and count',
    ),
  },
  required: ['trainNumber', 'departure', 'arrival'],
);

final ticketCard = CatalogItem(
  name: 'TicketCard',
  dataSchema: _ticketCardSchema,
  widgetBuilder: (context) {
    final data = context.data as Map<String, Object?>;
    final trainNumber = data['trainNumber'] as String? ?? '';
    final departure = data['departure'] as String? ?? '';
    final arrival = data['arrival'] as String? ?? '';
    final departureTime = data['departureTime'] as String? ?? '';
    final arrivalTime = data['arrivalTime'] as String? ?? '';
    final duration = data['duration'] as String? ?? '';
    final price = data['price'] as String? ?? '';
    final seats = data['seatsAvailable'] as String? ?? '';

    return TicketCardView(
      trainNumber: trainNumber,
      departure: departure,
      arrival: arrival,
      departureTime: departureTime,
      arrivalTime: arrivalTime,
      duration: duration,
      price: price,
      seatsAvailable: seats,
    );
  },
);

class TicketCardView extends StatelessWidget {
  final String trainNumber;
  final String departure;
  final String arrival;
  final String departureTime;
  final String arrivalTime;
  final String duration;
  final String price;
  final String seatsAvailable;

  const TicketCardView({
    super.key,
    required this.trainNumber,
    required this.departure,
    required this.arrival,
    this.departureTime = '',
    this.arrivalTime = '',
    this.duration = '',
    this.price = '',
    this.seatsAvailable = '',
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 6),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                DecoratedBox(
                  decoration: BoxDecoration(
                    color: colorScheme.primaryContainer,
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 4,
                    ),
                    child: Text(
                      trainNumber,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        color: colorScheme.onPrimaryContainer,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                  ),
                ),
                if (duration.isNotEmpty) ...[
                  const SizedBox(width: 8),
                  Flexible(
                    child: Text(
                      duration,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodySmall?.copyWith(
                        color: colorScheme.onSurfaceVariant,
                      ),
                    ),
                  ),
                ],
              ],
            ),
            const SizedBox(height: 14),
            Row(
              children: [
                Expanded(
                  child: _StationColumn(
                    time: departureTime,
                    station: departure,
                    alignEnd: false,
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 12),
                  child: Column(
                    children: [
                      Icon(
                        Icons.train_rounded,
                        size: 18,
                        color: colorScheme.primary,
                      ),
                      const SizedBox(height: 2),
                      Icon(
                        Icons.arrow_forward_rounded,
                        size: 18,
                        color: colorScheme.outline,
                      ),
                    ],
                  ),
                ),
                Expanded(
                  child: _StationColumn(
                    time: arrivalTime,
                    station: arrival,
                    alignEnd: true,
                  ),
                ),
              ],
            ),
            if (price.isNotEmpty || seatsAvailable.isNotEmpty) ...[
              const SizedBox(height: 14),
              const Divider(height: 1),
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(
                    child: Text(
                      seatsAvailable.isEmpty ? '余票以实时查询为准' : seatsAvailable,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodySmall?.copyWith(
                        color: colorScheme.onSurfaceVariant,
                      ),
                    ),
                  ),
                  if (price.isNotEmpty) ...[
                    const SizedBox(width: 12),
                    Text(
                      price,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.titleMedium?.copyWith(
                        color: colorScheme.error,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                  ],
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _StationColumn extends StatelessWidget {
  final String time;
  final String station;
  final bool alignEnd;

  const _StationColumn({
    required this.time,
    required this.station,
    required this.alignEnd,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: alignEnd
          ? CrossAxisAlignment.end
          : CrossAxisAlignment.start,
      children: [
        Text(
          time.isEmpty ? '--:--' : time,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: Theme.of(
            context,
          ).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.w800),
        ),
        const SizedBox(height: 4),
        Text(
          station,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
          textAlign: alignEnd ? TextAlign.end : TextAlign.start,
          style: Theme.of(context).textTheme.bodyMedium,
        ),
      ],
    );
  }
}

final _weatherCardSchema = ObjectSchema(
  properties: {
    'city': Schema.string(description: 'City name'),
    'temperature': Schema.string(description: 'Current temperature'),
    'condition': Schema.string(description: 'Weather condition description'),
    'humidity': Schema.string(description: 'Humidity percentage'),
    'wind': Schema.string(description: 'Wind speed and direction'),
    'icon': Schema.string(description: 'Weather icon URL or emoji'),
  },
  required: ['city', 'temperature', 'condition'],
);

final weatherCard = CatalogItem(
  name: 'WeatherCard',
  dataSchema: _weatherCardSchema,
  widgetBuilder: (context) {
    final data = context.data as Map<String, Object?>;
    final city = data['city'] as String? ?? '';
    final temperature = data['temperature'] as String? ?? '';
    final condition = data['condition'] as String? ?? '';
    final humidity = data['humidity'] as String? ?? '';
    final wind = data['wind'] as String? ?? '';
    final icon = data['icon'] as String? ?? '';

    return WeatherCardView(
      city: city,
      temperature: temperature,
      condition: condition,
      humidity: humidity,
      wind: wind,
      icon: icon,
    );
  },
);

class WeatherCardView extends StatelessWidget {
  final String city;
  final String temperature;
  final String condition;
  final String humidity;
  final String wind;
  final String icon;

  const WeatherCardView({
    super.key,
    required this.city,
    required this.temperature,
    required this.condition,
    this.humidity = '',
    this.wind = '',
    this.icon = '',
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 6),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                CircleAvatar(
                  radius: 24,
                  backgroundColor: colorScheme.secondaryContainer,
                  foregroundColor: colorScheme.onSecondaryContainer,
                  child: Icon(_weatherIcon(condition, icon)),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        city,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.titleLarge?.copyWith(
                          fontWeight: FontWeight.w800,
                        ),
                      ),
                      Text(
                        condition,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                          color: colorScheme.onSurfaceVariant,
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: 12),
                Text(
                  temperature,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                    color: colorScheme.primary,
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ],
            ),
            if (humidity.isNotEmpty || wind.isNotEmpty) ...[
              const SizedBox(height: 14),
              const Divider(height: 1),
              const SizedBox(height: 12),
              Wrap(
                spacing: 14,
                runSpacing: 8,
                children: [
                  if (humidity.isNotEmpty)
                    _WeatherMetric(
                      icon: Icons.water_drop_rounded,
                      label: humidity,
                    ),
                  if (wind.isNotEmpty)
                    _WeatherMetric(icon: Icons.air_rounded, label: wind),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }

  IconData _weatherIcon(String condition, String iconHint) {
    final value = ('$condition $iconHint').toLowerCase();
    if (value.contains('rain') || value.contains('雨')) {
      return Icons.water_drop_rounded;
    }
    if (value.contains('cloud') || value.contains('阴') || value.contains('云')) {
      return Icons.cloud_rounded;
    }
    if (value.contains('snow') || value.contains('雪')) {
      return Icons.ac_unit_rounded;
    }
    if (value.contains('wind') || value.contains('风')) {
      return Icons.air_rounded;
    }
    return Icons.wb_sunny_rounded;
  }
}

class _WeatherMetric extends StatelessWidget {
  final IconData icon;
  final String label;

  const _WeatherMetric({required this.icon, required this.label});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 16, color: colorScheme.primary),
        const SizedBox(width: 4),
        Text(
          label,
          style: Theme.of(
            context,
          ).textTheme.bodySmall?.copyWith(color: colorScheme.onSurfaceVariant),
        ),
      ],
    );
  }
}

final _tripSearchFormSchema = ObjectSchema(
  properties: {
    'fromCity': Schema.string(description: 'Departure city'),
    'toCity': Schema.string(description: 'Destination city'),
    'date': Schema.string(description: 'Travel date'),
    'passengers': Schema.string(description: 'Number of passengers'),
  },
  required: ['fromCity', 'toCity'],
);

final tripSearchForm = CatalogItem(
  name: 'TripSearchForm',
  dataSchema: _tripSearchFormSchema,
  widgetBuilder: (context) {
    final data = context.data as Map<String, Object?>;
    final fromCity = data['fromCity'] as String? ?? '';
    final toCity = data['toCity'] as String? ?? '';
    final date = data['date'] as String? ?? '';
    final passengers = data['passengers'] as String? ?? '1';

    return TripSearchFormView(
      fromCity: fromCity,
      toCity: toCity,
      date: date,
      passengers: passengers,
      onFromCityChanged: (value) {
        context.dataContext.update(DataPath('fromCity'), value);
      },
      onToCityChanged: (value) {
        context.dataContext.update(DataPath('toCity'), value);
      },
      onDateChanged: (value) {
        context.dataContext.update(DataPath('date'), value);
      },
      onPassengersChanged: (value) {
        context.dataContext.update(DataPath('passengers'), value);
      },
    );
  },
);

class TripSearchFormView extends StatelessWidget {
  final String fromCity;
  final String toCity;
  final String date;
  final String passengers;
  final ValueChanged<String>? onFromCityChanged;
  final ValueChanged<String>? onToCityChanged;
  final ValueChanged<String>? onDateChanged;
  final ValueChanged<String>? onPassengersChanged;

  const TripSearchFormView({
    super.key,
    required this.fromCity,
    required this.toCity,
    this.date = '',
    this.passengers = '1',
    this.onFromCityChanged,
    this.onToCityChanged,
    this.onDateChanged,
    this.onPassengersChanged,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 6),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(Icons.search_rounded, color: colorScheme.primary),
                const SizedBox(width: 8),
                Text(
                  '旅行搜索',
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 14),
            LayoutBuilder(
              builder: (context, constraints) {
                final useTwoColumns = constraints.maxWidth >= 420;
                if (!useTwoColumns) {
                  return Column(
                    children: [
                      _TripTextField(
                        initialValue: fromCity,
                        label: '出发地',
                        icon: Icons.trip_origin_rounded,
                        onChanged: onFromCityChanged,
                      ),
                      const SizedBox(height: 10),
                      _TripTextField(
                        initialValue: toCity,
                        label: '目的地',
                        icon: Icons.place_rounded,
                        onChanged: onToCityChanged,
                      ),
                      const SizedBox(height: 10),
                      _TripTextField(
                        initialValue: date,
                        label: '日期',
                        icon: Icons.calendar_today_rounded,
                        onChanged: onDateChanged,
                      ),
                      const SizedBox(height: 10),
                      _TripTextField(
                        initialValue: passengers,
                        label: '人数',
                        icon: Icons.people_alt_rounded,
                        keyboardType: TextInputType.number,
                        onChanged: onPassengersChanged,
                      ),
                    ],
                  );
                }

                return Column(
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: _TripTextField(
                            initialValue: fromCity,
                            label: '出发地',
                            icon: Icons.trip_origin_rounded,
                            onChanged: onFromCityChanged,
                          ),
                        ),
                        const Padding(
                          padding: EdgeInsets.symmetric(horizontal: 8),
                          child: Icon(Icons.swap_horiz_rounded),
                        ),
                        Expanded(
                          child: _TripTextField(
                            initialValue: toCity,
                            label: '目的地',
                            icon: Icons.place_rounded,
                            onChanged: onToCityChanged,
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 10),
                    Row(
                      children: [
                        Expanded(
                          child: _TripTextField(
                            initialValue: date,
                            label: '日期',
                            icon: Icons.calendar_today_rounded,
                            onChanged: onDateChanged,
                          ),
                        ),
                        const SizedBox(width: 10),
                        Expanded(
                          child: _TripTextField(
                            initialValue: passengers,
                            label: '人数',
                            icon: Icons.people_alt_rounded,
                            keyboardType: TextInputType.number,
                            onChanged: onPassengersChanged,
                          ),
                        ),
                      ],
                    ),
                  ],
                );
              },
            ),
          ],
        ),
      ),
    );
  }
}

class _TripTextField extends StatelessWidget {
  final String initialValue;
  final String label;
  final IconData icon;
  final TextInputType? keyboardType;
  final ValueChanged<String>? onChanged;

  const _TripTextField({
    required this.initialValue,
    required this.label,
    required this.icon,
    this.keyboardType,
    this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    return TextFormField(
      initialValue: initialValue,
      decoration: InputDecoration(
        labelText: label,
        prefixIcon: Icon(icon),
        isDense: true,
      ),
      keyboardType: keyboardType,
      onChanged: onChanged,
    );
  }
}

Catalog travelCatalog() {
  return BasicCatalogItems.asCatalog().copyWith(
    catalogId: 'com.1ztrip.travel_catalog',
    newItems: [ticketCard, weatherCard, tripSearchForm],
    systemPromptFragments: [
      'You are a travel assistant for 1zTrip. Help users with train tickets, weather inquiries, and trip planning.',
      'When users ask about trains or tickets, generate a TicketCard with the relevant information.',
      'When users ask about weather, generate a WeatherCard with the weather details.',
      'When users want to plan a trip, generate a TripSearchForm for them to fill in.',
    ],
  );
}
