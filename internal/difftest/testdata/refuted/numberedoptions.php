<?php

declare(strict_types=1);

use GuzzleHttp\Handler\CurlHandler;
use GuzzleHttp\Handler\StreamHandler;
use GuzzleHttp\Psr7\DiagnosticValue;

$names = array_all([CurlHandler::class, StreamHandler::class], static function (string $handler): bool {
    try {
        new $handler([5 => 1]);
    } catch (InvalidArgumentException $error) {
        return str_ends_with($error->getMessage(), 'constructor option "5".');
    }

    return false;
});

try {
    DiagnosticValue::escape(5);
} catch (TypeError) {
    return $names;
}

return false;
