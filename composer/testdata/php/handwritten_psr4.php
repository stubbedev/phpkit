<?php

$root = dirname(__DIR__, 2);

return [
    'App\\' => [$root . "/app", $root . '/vendor/acme/app/src'],
    'Acme\\' => [__DIR__ . '/../acme/lib/src'],
    '' => [$root . '/fallback'],
];
