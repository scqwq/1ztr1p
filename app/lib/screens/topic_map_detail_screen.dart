import 'package:f_1ztrip/models/map_search.dart';
import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:f_1ztrip/widgets/mock_map_canvas.dart';
import 'package:flutter/material.dart';
import 'package:gap/gap.dart';

const _jianBlue = Color(0xff159df2);
const _jianOrange = Color(0xffff8a3d);
const _jianInk = Color(0xff073f5f);
const _jianMuted = Color(0xff6d8796);

class TopicMapDetailScreen extends StatelessWidget {
  final MockTopic topic;

  const TopicMapDetailScreen({super.key, required this.topic});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Stack(
        fit: StackFit.expand,
        children: [
          TripMapCanvas(
            pois: [
              for (final poi in topic.pois)
                MapPoiMarkerData(
                  id: poi.id,
                  name: poi.name,
                  coordinate: poi.coordinate,
                  icon: poi.icon,
                ),
            ],
            initialCenter: topic.id == 'nanjing-rain-walk'
                ? nanjingMapCenter
                : hangzhouMapCenter,
            initialZoom: 12.0,
          ),
          SafeArea(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(18, 18, 18, 0),
              child: Row(
                children: [
                  IconButton.filledTonal(
                    tooltip: '返回',
                    onPressed: () => Navigator.pop(context),
                    icon: const Icon(Icons.arrow_back_ios_new_rounded),
                    style: IconButton.styleFrom(
                      backgroundColor: Colors.white.withValues(alpha: 0.94),
                      foregroundColor: _jianInk,
                    ),
                  ),
                  const Spacer(),
                  FilledButton(
                    style: FilledButton.styleFrom(
                      backgroundColor: _jianBlue,
                      foregroundColor: Colors.white,
                      shape: const StadiumBorder(),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 18,
                        vertical: 12,
                      ),
                    ),
                    onPressed: () {},
                    child: const Text('批量添加地点'),
                  ),
                ],
              ),
            ),
          ),
          Positioned(
            right: 22,
            bottom: 300,
            child: FilledButton.tonalIcon(
              onPressed: () {},
              icon: const Icon(Icons.pin_drop_outlined),
              label: const Text('切换区域'),
              style: FilledButton.styleFrom(
                backgroundColor: Colors.white,
                foregroundColor: _jianInk,
                shape: const StadiumBorder(),
              ),
            ),
          ),
          Align(
            alignment: Alignment.bottomCenter,
            child: SafeArea(
              top: false,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(20, 0, 20, 22),
                child: _TopicDetailCard(topic: topic),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _TopicDetailCard extends StatelessWidget {
  final MockTopic topic;

  const _TopicDetailCard({required this.topic});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(28),
        boxShadow: [
          BoxShadow(
            color: _jianBlue.withValues(alpha: 0.16),
            blurRadius: 24,
            offset: const Offset(0, 12),
          ),
        ],
      ),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                ClipRRect(
                  borderRadius: BorderRadius.circular(8),
                  child: Image.asset(
                    topic.assetPath,
                    width: 108,
                    height: 132,
                    fit: BoxFit.cover,
                    semanticLabel: topic.title,
                  ),
                ),
                const Gap(14),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        topic.title,
                        maxLines: 3,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.headlineSmall
                            ?.copyWith(
                              color: _jianInk,
                              fontWeight: FontWeight.w900,
                              height: 1.14,
                            ),
                      ),
                      const Gap(10),
                      Row(
                        children: [
                          Icon(
                            Icons.bookmark_rounded,
                            color: _jianBlue,
                            size: 18,
                          ),
                          const Gap(8),
                          Expanded(
                            child: Text(
                              topic.author,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: Theme.of(context).textTheme.bodyMedium
                                  ?.copyWith(
                                    color: _jianMuted,
                                    fontWeight: FontWeight.w700,
                                  ),
                            ),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
              ],
            ),
            const Gap(18),
            Text(
              topic.description,
              style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                color: _jianInk.withValues(alpha: 0.86),
                height: 1.5,
              ),
            ),
            const Gap(24),
            Row(
              children: [
                Icon(Icons.directions_walk_rounded, color: _jianMuted),
                const Gap(8),
                Text(
                  topic.tag,
                  style: Theme.of(context).textTheme.bodyLarge?.copyWith(
                    color: _jianMuted,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                const Spacer(),
                FilledButton.icon(
                  key: const Key('swipe_topic_button'),
                  onPressed: () {},
                  icon: const Icon(Icons.touch_app_rounded),
                  label: const Text('划动查看'),
                  style: FilledButton.styleFrom(
                    backgroundColor: _jianOrange,
                    foregroundColor: Colors.white,
                    shape: const StadiumBorder(),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 18,
                      vertical: 12,
                    ),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
