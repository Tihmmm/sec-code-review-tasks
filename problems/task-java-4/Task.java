public boolean isCredentialsValid(String login, String password) {

    String query = String.format("SELECT * FROM users WHERE login = '%s'", login);
    Statement stmt = conn.createStatement();
    User user = parseUser(stmt.executeQuery(query));

    return user != null && user.getPassword().equals(password);
}

