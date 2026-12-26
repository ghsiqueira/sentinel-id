class ConnectedApp {
  ConnectedApp.fromJson(Map<String, dynamic> json)
    : id = json['app_id'],
      name = json['app'],
      host = Uri.parse(json['url']).host,
      userAgent = json['user_agent'],
      lastLogin = DateTime.parse(json['last_at']).toLocal();

  final String id;
  final String name;
  final String host;
  final String userAgent;
  final DateTime lastLogin;
}
