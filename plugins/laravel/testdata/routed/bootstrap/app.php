<?php

use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Support\Facades\Route;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        api: [__DIR__.'/../routes/api.php'],
        then: function () {
            Route::middleware('web')->name('hooks.')->group(base_path('routes/hooks.php'));
        },
    )
    ->withMiddleware(function (Middleware $middleware) {
        $middleware->alias(['audited' => \Store\Http\Middleware\Audit::class]);
        $middleware->group('shop', ['web']);
        $middleware->appendToGroup('shop', 'audited');
    })
    ->create();
