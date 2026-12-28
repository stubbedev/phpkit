<?php

namespace Resting;

function configured()
{
    $config = require __DIR__ . '/config.php';

    return $config['size'];
}
