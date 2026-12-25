<?php

namespace {
    define('Own', 1);
}

namespace Checks {
    \define('E_ALL', 1);

    if (PHP_VERSION_ID < 80100) {
        define('PHP_FLOAT_DIG', 15);
    }
    if (defined('PHP_EOL') === false) {
        define('PHP_EOL', "\n");
    }
    defined('SORT_DESC') ?: define('SORT_DESC', 3);
    @define('CASE_LOWER', 1);
    if (defined('LOCK_SH')) {
        return;
    }
    define('LOCK_SH', 1);
}
