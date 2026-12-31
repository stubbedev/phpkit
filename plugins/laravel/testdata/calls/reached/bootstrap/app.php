<?php

use Illuminate\Foundation\Application;

return Application::configure(basePath: dirname(__DIR__))
    ->withEvents(discover: [__DIR__ . '/../domain/*/Listeners'])
    ->create();
