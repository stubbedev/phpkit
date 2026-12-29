<?php

return [
    'app' => [
        'name' => 'Cached',
        'env' => 'production',
        'key' => 'base64:a2tra2tra2tra2tra2tra2tra2tra2tra2tra2tra2s=',
        'timezone' => 'UTC',
        'locale' => 'en',
        'fallback_locale' => 'en',
        'providers' => [
            Illuminate\Foundation\Providers\ConsoleSupportServiceProvider::class,
            Illuminate\Foundation\Providers\FoundationServiceProvider::class,
            Illuminate\Filesystem\FilesystemServiceProvider::class,
            Illuminate\Translation\TranslationServiceProvider::class,
            Cached\Providers\CachedProvider::class,
        ],
    ],
    'logging' => ['default' => 'null', 'channels' => ['null' => ['driver' => 'monolog', 'handler' => Monolog\Handler\NullHandler::class]]],
    'cached' => ['from' => 'cache'],
];
