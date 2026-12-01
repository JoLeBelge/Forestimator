import 'dart:convert';
import 'dart:core';

import 'package:crypto/crypto.dart';
import 'package:http/http.dart' as http;

//import 'package:firebase_auth/firebase_auth.dart';
//import 'package:flutter_facebook_auth/flutter_facebook_auth.dart';

class Login {
  String? _token;
  String? get token => _token;
  String? usermail = "";
  String? password = "";
  String? method = "login";

  void setToken(String token) async {
    _token = token;
  }

  void clearToken() {
    _token = null;
  }

  bool isLoggedIn() {
    return _token != null;
  }

  Future<void> login(String mail, String password, {String? name, String? forename}) async {
    switch (method) {
      case "login":
        await requestTokenFromServer(mail, password);
      case "register":
        await registerOnServer(mail, password, name!, forename!);
      //case "facebook": await signInWithFacebook();
    }
  }

  Future<void> requestTokenFromServer(String mail, String password) async {
    String hashedPassword = sha256.convert(utf8.encode(password)).toString();
    http.Response res = await http.post(
      Uri.parse('https://forestimator.gembloux.ulg.ac.be/dev/login'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({'username': mail, 'password_hash': hashedPassword}), // Set body here
    );
   
    setToken(res.body.split('token:').length > 1 ? res.body.split('token:')[1].trim() : 'not registered on server');
    return;
  }

  Future<void> registerOnServer(String mail, String password, String name, String forename) async {
    String hashedPassword = sha256.convert(utf8.encode(password)).toString();
    http.Response res = await http.post(
      Uri.parse('https://forestimator.gembloux.ulg.ac.be/dev/register'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({'username': mail, 'name': name, 'forename': forename, 'password_hash': hashedPassword}), // Set body here
    );
    return;
  }

  /*  final FirebaseAuth _auth = FirebaseAuth.instance;
  final String backendUrl = "https://forestimator.gembloux.ulg.ac.be/auth/${gl.login.method}";

  Future<void> signInWithFacebook() async {
    try {
      // 1. Trigger Facebook Login to get the Access Token
      final LoginResult result = await FacebookAuth.instance.login();

      if (result.status == LoginStatus.success) {
        // 2. Create a Firebase Credential using the Facebook Access Token
        final OAuthCredential credential = FacebookAuthProvider.credential(result.accessToken!.token);

        // 3. Sign in to Firebase with the credential
        final UserCredential userCredential = await _auth.signInWithCredential(credential);
        final User? user = userCredential.user;

        if (user != null) {
          // 4. Get the ID Token (JWT) from Firebase
          final String? idToken = await user.getIdToken();

          if (idToken != null) {
            // 5. Send the token to your Go backend
            //await verifyTokenOnBackend(idToken);
          }
        }
      } else {
        gl.print("Facebook Login Failed: ${result.message}");
      }
    } catch (e) {
      gl.print("Error during Facebook Auth: $e");
    }
  }*/
}
