<?php

return [
    'name' => env('APP_NAME', 'Fixture'),
    'env' => env('APP_ENV', 'production'),
    'key' => 'base64:a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s=',
    'timezone' => 'UTC',
    'level' => App\Support\Level::HIGH,
    'nowhere' => realpath(storage_path('nowhere')),
    'token' => bin2hex(random_bytes(4)),
];
