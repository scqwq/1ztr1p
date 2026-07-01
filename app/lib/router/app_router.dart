import 'package:f_1ztrip/mock/trip_mock_data.dart';
import 'package:f_1ztrip/models/ticket_plan_request.dart';
import 'package:f_1ztrip/providers/auth_provider.dart';
import 'package:f_1ztrip/screens/async_plan_result_screen.dart';
import 'package:f_1ztrip/screens/async_plan_screen.dart';
import 'package:f_1ztrip/screens/chat_screen.dart';
import 'package:f_1ztrip/screens/destination_search_screen.dart';
import 'package:f_1ztrip/screens/login_screen.dart';
import 'package:f_1ztrip/screens/message_center_screen.dart';
import 'package:f_1ztrip/screens/notification_settings_screen.dart';
import 'package:f_1ztrip/screens/place_detail_screen.dart';
import 'package:f_1ztrip/screens/profile_settings_screen.dart';
import 'package:f_1ztrip/screens/topic_map_detail_screen.dart';
import 'package:f_1ztrip/screens/trip_shell_screen.dart';
import 'package:f_1ztrip/screens/user_profile_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

final rootNavigatorKey = GlobalKey<NavigatorState>();

final appRouterProvider = Provider<GoRouter>((ref) {
  final auth = ref.watch(authStateProvider);
  final initialLocation = ref.watch(initialRouteProvider);

  return GoRouter(
    navigatorKey: rootNavigatorKey,
    initialLocation: initialLocation,
    redirect: (context, state) {
      final location = state.matchedLocation;
      final isLogin = location == AppRoutes.login;
      final isLoading = location == AppRoutes.loading;
      final isAuthenticated = auth.valueOrNull ?? false;

      if (auth.isLoading) {
        return isLoading ? null : AppRoutes.loading;
      }

      if (isLoading) {
        return isAuthenticated ? AppRoutes.trip : AppRoutes.login;
      }

      if (!isAuthenticated && !isLogin) {
        return AppRoutes.login;
      }

      if (isAuthenticated && isLogin) {
        return AppRoutes.trip;
      }

      return null;
    },
    routes: [
      GoRoute(
        path: AppRoutes.loading,
        builder: (context, state) => const _RouteLoadingScreen(),
      ),
      GoRoute(
        path: AppRoutes.login,
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: AppRoutes.trip,
        builder: (context, state) => const TripShellScreen(),
      ),
      GoRoute(
        path: AppRoutes.destinationSearch,
        builder: (context, state) => const DestinationSearchScreen(),
      ),
      GoRoute(
        path: AppRoutes.asyncPlan,
        builder: (context, state) {
          final extra = state.extra;
          if (extra is AsyncPlanRouteExtra) {
            return AsyncPlanScreen(
              initialPrompt: extra.initialPrompt,
              autoSubmit: extra.autoSubmit,
              initialAsyncId: extra.initialAsyncId,
              initialTitle: extra.initialTitle,
              ticketRequest: extra.ticketRequest,
            );
          }
          if (extra is String) {
            return AsyncPlanScreen(initialPrompt: extra);
          }
          return const AsyncPlanScreen();
        },
      ),
      GoRoute(
        path: AppRoutes.asyncPlanResult,
        builder: (context, state) {
          final extra = state.extra;
          if (extra is AsyncPlanResultRouteExtra) {
            return AsyncPlanResultScreen(
              asyncId: extra.asyncId,
              title: extra.title,
            );
          }
          final asyncId = state.uri.queryParameters['id'] ?? '';
          return AsyncPlanResultScreen(asyncId: asyncId);
        },
      ),
      GoRoute(
        path: AppRoutes.chat,
        builder: (context, state) {
          final extra = state.extra;
          if (extra is ChatRouteExtra) {
            return ChatScreen(
              conversationId: extra.conversationId,
              title: extra.title,
              initialPrompt: extra.initialPrompt,
            );
          }
          if (extra is String) {
            return ChatScreen(initialPrompt: extra);
          }
          return const ChatScreen();
        },
      ),
      GoRoute(
        path: AppRoutes.profile,
        builder: (context, state) => const UserProfileScreen(),
      ),
      GoRoute(
        path: AppRoutes.settings,
        builder: (context, state) => const ProfileSettingsScreen(),
      ),
      GoRoute(
        path: AppRoutes.messages,
        builder: (context, state) => const MessageCenterScreen(),
      ),
      GoRoute(
        path: AppRoutes.notifications,
        builder: (context, state) => const NotificationSettingsScreen(),
      ),
      GoRoute(
        path: AppRoutes.placeDetail,
        builder: (context, state) {
          final extra = state.extra;
          if (extra is PlaceDetailRouteExtra) {
            return PlaceDetailScreen(
              name: extra.name,
              subtitle: extra.subtitle,
              description: extra.description,
              assetPath: extra.assetPath,
            );
          }
          return const PlaceDetailScreen(name: '目的地', subtitle: '地点详情');
        },
      ),
      GoRoute(
        path: '${AppRoutes.topic}/:topicId',
        builder: (context, state) {
          final topicId = state.pathParameters['topicId'];
          final topic = mockTopics.firstWhere(
            (item) => item.id == topicId,
            orElse: () => mockTopics.first,
          );
          return TopicMapDetailScreen(topic: topic);
        },
      ),
    ],
  );
});

final initialRouteProvider = Provider<String>((ref) => AppRoutes.trip);

class AppRoutes {
  static const loading = '/loading';
  static const login = '/login';
  static const trip = '/trip';
  static const destinationSearch = '/destination-search';
  static const asyncPlan = '/async-plan';
  static const asyncPlanResult = '/async-plan-result';
  static const chat = '/chat';
  static const profile = '/profile';
  static const settings = '/settings';
  static const messages = '/messages';
  static const notifications = '/notifications';
  static const placeDetail = '/place-detail';
  static const topic = '/topic';
}

class AsyncPlanRouteExtra {
  final String? initialPrompt;
  final bool autoSubmit;
  final String? initialAsyncId;
  final String? initialTitle;
  final TicketPlanRequest? ticketRequest;

  const AsyncPlanRouteExtra({
    this.initialPrompt,
    this.autoSubmit = false,
    this.initialAsyncId,
    this.initialTitle,
    this.ticketRequest,
  });
}

class AsyncPlanResultRouteExtra {
  final String asyncId;
  final String? title;

  const AsyncPlanResultRouteExtra({required this.asyncId, this.title});
}

class ChatRouteExtra {
  final String? conversationId;
  final String? title;
  final String? initialPrompt;

  const ChatRouteExtra({this.conversationId, this.title, this.initialPrompt});
}

class PlaceDetailRouteExtra {
  final String name;
  final String subtitle;
  final String description;
  final String assetPath;

  const PlaceDetailRouteExtra({
    required this.name,
    required this.subtitle,
    this.description = '',
    this.assetPath = 'assets/images/west_lake_hangzhou.jpg',
  });
}

class _RouteLoadingScreen extends StatelessWidget {
  const _RouteLoadingScreen();

  @override
  Widget build(BuildContext context) {
    return const Scaffold(body: Center(child: CircularProgressIndicator()));
  }
}
