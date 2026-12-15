class LoginRequest {
  LoginRequest.fromJson(Map<String, dynamic> json)
    : id = json['request_id'],
      challenge = json['challenge'],
      deviceInfo = json['device_info'],
      ipAddress = json['ip_address'],
      location = json['location'];

  final String id;
  final String challenge;
  final String deviceInfo;
  final String ipAddress;
  final String location;

  /// Precisa ser idêntica a services.ApprovalMessage, no backend.
  String get approvalMessage => 'sentinel-login-approval:v1:$id:$challenge';
}
