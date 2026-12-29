<?php

use Open\Providers\OpenProvider;

$extra = getenv('OPEN_PROVIDERS') ?: [];

return Illuminate\Foundation\Application::configure(basePath: dirname(__DIR__))
    ->withProviders([OpenProvider::class, ...$extra])
    ->create();
