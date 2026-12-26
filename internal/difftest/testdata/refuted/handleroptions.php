<?php

declare(strict_types=1);

use GuzzleHttp\Handler\CurlMultiHandler;

$accepts = static function (array $options): bool {
    try {
        new CurlMultiHandler($options);
    } catch (\InvalidArgumentException) {
        return false;
    }

    return true;
};
foreach ([[1], [-1 => 1], ['5' => 1], ['' => 1], ['unknown' => 1]] as $unknown) {
    if ($accepts($unknown) || $accepts(['select_timeout' => 1] + $unknown) || $accepts($unknown + ['max_host_connections' => 2])) {
        return false;
    }
}

return $accepts([])
    && $accepts(['select_timeout' => 1])
    && $accepts(['max_host_connections' => 2, 'options' => [], 'select_timeout' => 1])
    && (new \ReflectionMethod(CurlMultiHandler::class, 'addConnectionCapOptions'))->isPrivate()
    && (new \ReflectionMethod(CurlMultiHandler::class, 'firstConnectionCapOption'))->isPrivate();
