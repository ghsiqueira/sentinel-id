class Session {
  Session.fromJson(Map<String, dynamic> json)
    : id = json['id'],
      deviceInfo = json['device_info'],
      ipAddress = json['ip_address'],
      location = json['location'],
      lastUsedAt = DateTime.parse(json['last_used_at']).toLocal(),
      isCurrent = json['is_current'];

  final String id;
  final String deviceInfo;
  final String ipAddress;
  final String location;
  final DateTime lastUsedAt;
  final bool isCurrent;
}
