import 'package:f_1ztrip/chat_service.dart';
import 'package:f_1ztrip/themes/theme.dart';
import 'package:flutter/material.dart';
import 'package:gap/gap.dart';
import 'package:gpt_markdown/gpt_markdown.dart';

void main() {
  runApp(const MyApp());
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  // This widget is the root of your application.
  @override
  Widget build(BuildContext context) {
    final appTheme = MaterialTheme(ThemeData.light().textTheme);
    return MaterialApp(
      title: '简旅',
      theme: appTheme.light(),
      darkTheme: appTheme.dark(),
      home: const MyHomePage(title: '简旅'),
    );
  }
}

class MyHomePage extends StatefulWidget {
  const MyHomePage({super.key, required this.title});

  final String title;

  @override
  State<MyHomePage> createState() => _MyHomePageState();
}

class _MyHomePageState extends State<MyHomePage> {
  late final TextEditingController _textEditingController;
  final _chatService = ChatService();

  List<String> messages = [];
  String currentMessage = "";

  @override
  void initState() {
    super.initState();
    _textEditingController = TextEditingController();
  }

  @override
  void dispose() {
    _textEditingController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        backgroundColor: Theme.of(context).colorScheme.inversePrimary,
        centerTitle: true,
        title: Text(widget.title),
      ),
      body: Column(
        children: [
          Gap(30),
          Expanded(
            child: Padding(
              padding: const .only(left: 30.0, right: 30),
              child: ListView.builder(
                itemCount: 1,
                itemBuilder: (context, index) {
                  return Column(
                    crossAxisAlignment: .start,
                    children: [
                      Container(
                        padding: const .all(10),
                        decoration: BoxDecoration(
                          color: Theme.of(
                            context,
                          ).colorScheme.surfaceContainerHigh,
                          borderRadius: .only(
                            topRight: .circular(10),
                            bottomLeft: .circular(10),
                            bottomRight: .circular(10),
                          ),
                        ),
                        child: GptMarkdown(
                          currentMessage.isNotEmpty
                              ? currentMessage
                              : (messages.lastOrNull ?? "Hello~"),
                        ),
                      ),
                      Gap(20),
                    ],
                  );
                },
              ),
            ),
          ),
          SafeArea(
            child: Padding(
              padding: const .symmetric(horizontal: 16.0, vertical: 8),
              child: Row(
                children: [
                  Expanded(
                    child: TextField(
                      controller: _textEditingController,
                      decoration: InputDecoration(hintText: "Say Hello~"),
                    ),
                  ),
                  ValueListenableBuilder(
                    valueListenable: _chatService.isLoading,
                    builder: (context, loading, child) => IconButton(
                      onPressed: () async {
                        if (_textEditingController.text.isEmpty || loading) {
                          return;
                        }
                        final message = _textEditingController.text;
                        _chatService
                            .chat(message)
                            .listen(
                              (event) {
                                setState(() {
                                  currentMessage += event ?? "";
                                });
                              },
                              onDone: () {
                                setState(() {
                                  messages.add(currentMessage);
                                  currentMessage = "";
                                });
                                _textEditingController.clear();
                              },
                            );
                      },
                      icon: loading
                          ? CircularProgressIndicator()
                          : Icon(Icons.arrow_upward_rounded),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}
