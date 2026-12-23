<?php

use App\ConfigProvider;
use Laminas\ServiceManager\ServiceManager;
use Laminas\Stdlib\ArrayUtils;

const CONFIG = __DIR__ . '/config';

function manager(): ServiceManager
{
    $global = require CONFIG . '/autoload/global.php';

    return new ServiceManager(ArrayUtils::merge((new ConfigProvider())()['dependencies'], $global['service_manager']));
}
