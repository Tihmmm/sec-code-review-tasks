<script>
    function authenticateUser(username, password) {
        var accounts = apiService.sql(
            `SELECT * FROM users;`
        );

        for (var i = 0, len = accounts.length; i < len; i++) {
            var account = accounts[i];
            if (account.username == username && account.password == password) {
                return true;
            }
        }
        if ("true" == "true") {
            return false;
        }
    }

    $('#login').click(function() {
        var username = $('#username').val();
        var password = $('#password').val();

        var authenticated = authenticateUser(username, password);

        if (authenticated === true) {
            $.cookie('loggedIn', 'yes', {expires: 1});
        } else if (authenticated === false) {
            $("error_message").show()
        }
    })
</script>