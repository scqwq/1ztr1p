import 'package:flutter/material.dart';
import 'package:gap/gap.dart';

class TravelPhoto {
  final String assetPath;
  final String label;
  final String sourceUrl;

  const TravelPhoto({
    required this.assetPath,
    required this.label,
    required this.sourceUrl,
  });
}

class TravelPhotos {
  static const westLake = TravelPhoto(
    assetPath: 'assets/images/west_lake_hangzhou.jpg',
    label: '杭州西湖旅行照片',
    sourceUrl: 'https://commons.wikimedia.org/wiki/File:West_Lake_Hangzhou.jpg',
  );

  static const highSpeedTrain = TravelPhoto(
    assetPath: 'assets/images/beijing_tianjin_train.jpg',
    label: 'CR400AF-Z 高铁商务座内饰照片',
    sourceUrl:
        'https://commons.wikimedia.org/wiki/File:Car_1_business_class_interior_of_CR400AF-Z-2276_(2023042143014).jpg',
  );

  static const planeWindow = TravelPhoto(
    assetPath: 'assets/images/plane_window.jpg',
    label: '飞机窗外旅行照片',
    sourceUrl:
        'https://commons.wikimedia.org/wiki/File:Plane_Window_(Unsplash).jpg',
  );

  static const hotelRoom = TravelPhoto(
    assetPath: 'assets/images/hotel_room.jpg',
    label: '酒店房间照片',
    sourceUrl:
        'https://commons.wikimedia.org/wiki/File:Room_on_37th_floor_at_One_UN_Millennium_Hotel.jpg',
  );
}

class TravelQuickAction {
  final IconData icon;
  final String label;
  final String prompt;
  final TravelPhoto photo;

  const TravelQuickAction({
    required this.icon,
    required this.label,
    required this.prompt,
    required this.photo,
  });
}

const travelQuickActions = [
  TravelQuickAction(
    icon: Icons.train_rounded,
    label: '火车票',
    prompt: '查明天北京到上海的高铁，优先推荐上午出发。',
    photo: TravelPhotos.highSpeedTrain,
  ),
  TravelQuickAction(
    icon: Icons.flight_takeoff_rounded,
    label: '机票',
    prompt: '帮我比较下周五上海到成都的机票，关注直飞和价格。',
    photo: TravelPhotos.planeWindow,
  ),
  TravelQuickAction(
    icon: Icons.hotel_rounded,
    label: '酒店',
    prompt: '比较三家适合亲子入住、交通方便的酒店。',
    photo: TravelPhotos.hotelRoom,
  ),
  TravelQuickAction(
    icon: Icons.wb_cloudy_rounded,
    label: '天气',
    prompt: '查一下目的地未来三天的天气，并给我穿搭建议。',
    photo: TravelPhotos.westLake,
  ),
  TravelQuickAction(
    icon: Icons.map_rounded,
    label: '行程',
    prompt: '帮我安排周末杭州两日游，节奏轻松一点。',
    photo: TravelPhotos.westLake,
  ),
  TravelQuickAction(
    icon: Icons.translate_rounded,
    label: '翻译',
    prompt: '帮我把菜单和旅行常用语翻译成当地语言。',
    photo: TravelPhotos.hotelRoom,
  ),
];

const travelStarterPrompts = [
  '帮我安排周末杭州两日游',
  '查明天北京到上海高铁',
  '比较三家亲子酒店',
  '做一份轻松不赶路的旅行计划',
];

class TravelStory {
  final String title;
  final String subtitle;
  final String tag;
  final TravelPhoto photo;

  const TravelStory({
    required this.title,
    required this.subtitle,
    required this.tag,
    required this.photo,
  });
}

const travelStories = [
  TravelStory(
    title: '从灵感到路线',
    subtitle: '把想去的地方整理成每天能走完的计划',
    tag: '行程',
    photo: TravelPhotos.westLake,
  ),
  TravelStory(
    title: '住行一起看',
    subtitle: '用 Agent 对齐车票、航班、酒店和天气',
    tag: 'Agent',
    photo: TravelPhotos.highSpeedTrain,
  ),
  TravelStory(
    title: '落地更从容',
    subtitle: '翻译、菜单、交通建议放进同一个会话',
    tag: '随身',
    photo: TravelPhotos.hotelRoom,
  ),
];

class ZTripBrandMark extends StatelessWidget {
  final double size;

  const ZTripBrandMark({super.key, this.size = 44});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Container(
      width: size,
      height: size,
      decoration: BoxDecoration(
        color: colorScheme.primaryContainer,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Icon(
        Icons.route_rounded,
        color: colorScheme.onPrimaryContainer,
        size: size * 0.56,
      ),
    );
  }
}

class ZTripPromptChip extends StatelessWidget {
  final String label;
  final ValueChanged<String>? onSelected;

  const ZTripPromptChip({super.key, required this.label, this.onSelected});

  @override
  Widget build(BuildContext context) {
    return ActionChip(
      label: Text(label),
      avatar: const Icon(Icons.auto_awesome_rounded, size: 16),
      onPressed: onSelected == null ? null : () => onSelected!(label),
    );
  }
}

class TravelPhotoImage extends StatelessWidget {
  final TravelPhoto photo;
  final double? height;
  final double borderRadius;
  final BoxFit fit;

  const TravelPhotoImage({
    super.key,
    required this.photo,
    this.height,
    this.borderRadius = 8,
    this.fit = BoxFit.cover,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return ClipRRect(
      borderRadius: BorderRadius.circular(borderRadius),
      child: Image.asset(
        photo.assetPath,
        height: height,
        width: double.infinity,
        fit: fit,
        semanticLabel: photo.label,
        errorBuilder: (context, error, stackTrace) {
          return _PhotoFallback(
            height: height,
            label: photo.label,
            color: colorScheme.surfaceContainerHigh,
            iconColor: colorScheme.onSurfaceVariant,
          );
        },
      ),
    );
  }
}

class _PhotoFallback extends StatelessWidget {
  final double? height;
  final String label;
  final Color color;
  final Color iconColor;

  const _PhotoFallback({
    required this.height,
    required this.label,
    required this.color,
    required this.iconColor,
  });

  @override
  Widget build(BuildContext context) {
    return Semantics(
      image: true,
      label: label,
      child: Container(
        height: height,
        width: double.infinity,
        color: color,
        alignment: Alignment.center,
        child: Icon(Icons.image_rounded, color: iconColor),
      ),
    );
  }
}

class TravelPhotoCard extends StatelessWidget {
  final TravelPhoto photo;
  final String title;
  final String subtitle;
  final String? tag;

  const TravelPhotoCard({
    super.key,
    required this.photo,
    required this.title,
    required this.subtitle,
    this.tag,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      clipBehavior: Clip.antiAlias,
      child: Stack(
        children: [
          Positioned.fill(child: TravelPhotoImage(photo: photo)),
          Positioned.fill(
            child: DecoratedBox(
              decoration: BoxDecoration(
                gradient: LinearGradient(
                  begin: Alignment.topCenter,
                  end: Alignment.bottomCenter,
                  colors: [
                    Colors.transparent,
                    colorScheme.scrim.withValues(alpha: 0.68),
                  ],
                ),
              ),
            ),
          ),
          Positioned(
            left: 12,
            right: 12,
            top: 12,
            child: tag == null
                ? const SizedBox.shrink()
                : Align(
                    alignment: Alignment.topLeft,
                    child: DecoratedBox(
                      decoration: BoxDecoration(
                        color: Colors.white.withValues(alpha: 0.9),
                        borderRadius: BorderRadius.circular(999),
                      ),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 10,
                          vertical: 5,
                        ),
                        child: Text(
                          tag!,
                          style: Theme.of(context).textTheme.labelSmall
                              ?.copyWith(
                                color: colorScheme.primary,
                                fontWeight: FontWeight.w800,
                              ),
                        ),
                      ),
                    ),
                  ),
          ),
          Positioned(
            left: 14,
            right: 14,
            bottom: 14,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    color: Colors.white,
                    fontWeight: FontWeight.w800,
                  ),
                ),
                const Gap(4),
                Text(
                  subtitle,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: Colors.white.withValues(alpha: 0.88),
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class TravelStoryDeck extends StatelessWidget {
  const TravelStoryDeck({super.key});

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 172,
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        itemCount: travelStories.length,
        separatorBuilder: (_, _) => const Gap(10),
        itemBuilder: (context, index) {
          final story = travelStories[index];
          return SizedBox(
            width: 218,
            child: TravelPhotoCard(
              photo: story.photo,
              title: story.title,
              subtitle: story.subtitle,
              tag: story.tag,
            ),
          );
        },
      ),
    );
  }
}

class ZTripAgentPanel extends StatelessWidget {
  final ValueChanged<String> onStart;

  const ZTripAgentPanel({super.key, required this.onStart});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Card(
      color: colorScheme.primaryContainer.withValues(alpha: 0.58),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                DecoratedBox(
                  decoration: BoxDecoration(
                    color: colorScheme.primary,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Padding(
                    padding: const EdgeInsets.all(8),
                    child: Icon(
                      Icons.auto_awesome_rounded,
                      color: colorScheme.onPrimary,
                      size: 20,
                    ),
                  ),
                ),
                const Gap(10),
                Expanded(
                  child: Text(
                    '简旅 Agent',
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      color: colorScheme.onPrimaryContainer,
                      fontWeight: FontWeight.w800,
                    ),
                  ),
                ),
              ],
            ),
            const Gap(12),
            Text(
              '不用在攻略、地图、车票和天气之间来回切换。说出时间、偏好和预算，简旅会先问清楚，再生成可调整的旅行计划。',
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: colorScheme.onPrimaryContainer,
                height: 1.45,
              ),
            ),
            const Gap(14),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                for (final prompt in travelStarterPrompts)
                  ZTripPromptChip(label: prompt, onSelected: onStart),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class TravelServiceGrid extends StatelessWidget {
  final ValueChanged<TravelQuickAction> onSelected;

  const TravelServiceGrid({super.key, required this.onSelected});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return LayoutBuilder(
      builder: (context, constraints) {
        final columns = constraints.maxWidth >= 520 ? 6 : 3;
        return GridView.builder(
          shrinkWrap: true,
          physics: const NeverScrollableScrollPhysics(),
          itemCount: travelQuickActions.length,
          gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
            crossAxisCount: columns,
            crossAxisSpacing: 8,
            mainAxisSpacing: 8,
            childAspectRatio: 1.08,
          ),
          itemBuilder: (context, index) {
            final action = travelQuickActions[index];
            return Semantics(
              button: true,
              label: '打开${action.label}助手',
              child: Material(
                color: colorScheme.surfaceContainerLowest,
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(8),
                  side: BorderSide(color: colorScheme.outlineVariant),
                ),
                clipBehavior: Clip.antiAlias,
                child: InkWell(
                  onTap: () => onSelected(action),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Expanded(
                        child: Stack(
                          fit: StackFit.expand,
                          children: [
                            TravelPhotoImage(
                              photo: action.photo,
                              borderRadius: 0,
                            ),
                            Align(
                              alignment: Alignment.topRight,
                              child: Padding(
                                padding: const EdgeInsets.all(6),
                                child: DecoratedBox(
                                  decoration: BoxDecoration(
                                    color: colorScheme.surface.withValues(
                                      alpha: 0.86,
                                    ),
                                    borderRadius: BorderRadius.circular(8),
                                  ),
                                  child: Padding(
                                    padding: const EdgeInsets.all(5),
                                    child: Icon(
                                      action.icon,
                                      size: 16,
                                      color: colorScheme.primary,
                                    ),
                                  ),
                                ),
                              ),
                            ),
                          ],
                        ),
                      ),
                      Padding(
                        padding: const EdgeInsets.fromLTRB(8, 7, 8, 8),
                        child: Text(
                          action.label,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          textAlign: TextAlign.center,
                          style: Theme.of(context).textTheme.labelLarge
                              ?.copyWith(fontWeight: FontWeight.w700),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            );
          },
        );
      },
    );
  }
}

class ZTripComposer extends StatelessWidget {
  final TextEditingController controller;
  final bool isLoading;
  final String hintText;
  final VoidCallback onSend;

  const ZTripComposer({
    super.key,
    required this.controller,
    required this.isLoading,
    required this.hintText,
    required this.onSend,
  });

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colorScheme.surface,
        border: Border(top: BorderSide(color: colorScheme.outlineVariant)),
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 10, 16, 10),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Expanded(
                child: TextField(
                  controller: controller,
                  minLines: 1,
                  maxLines: 4,
                  decoration: InputDecoration(
                    hintText: hintText,
                    prefixIcon: const Icon(Icons.travel_explore_rounded),
                  ),
                  textInputAction: TextInputAction.send,
                  onSubmitted: (_) => onSend(),
                ),
              ),
              const Gap(8),
              Semantics(
                button: true,
                label: '发送旅行问题',
                child: FilledButton(
                  onPressed: isLoading ? null : onSend,
                  style: FilledButton.styleFrom(
                    minimumSize: const Size.square(48),
                    padding: EdgeInsets.zero,
                    shape: const CircleBorder(),
                  ),
                  child: isLoading
                      ? SizedBox(
                          height: 20,
                          width: 20,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: colorScheme.onPrimary,
                          ),
                        )
                      : const Icon(Icons.arrow_upward_rounded),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class SectionHeader extends StatelessWidget {
  final String title;
  final String? actionLabel;
  final VoidCallback? onAction;

  const SectionHeader({
    super.key,
    required this.title,
    this.actionLabel,
    this.onAction,
  });

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        Expanded(
          child: Text(
            title,
            style: Theme.of(
              context,
            ).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w800),
          ),
        ),
        if (actionLabel != null && onAction != null)
          TextButton(onPressed: onAction, child: Text(actionLabel!)),
      ],
    );
  }
}
