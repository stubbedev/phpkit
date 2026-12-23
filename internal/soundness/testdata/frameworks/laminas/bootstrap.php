<?php

const CONFIG = __DIR__ . '/config';

function manager(): Laminas\ServiceManager\ServiceManager
{
    return new Laminas\ServiceManager\ServiceManager((require CONFIG . '/autoload/global.php')['service_manager']);
}
