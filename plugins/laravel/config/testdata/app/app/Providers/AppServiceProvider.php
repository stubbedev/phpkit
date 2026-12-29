<?php

namespace App\Providers;

use App\Support\Tuner;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\URL;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        tune('tuned.function', ['a' => 1]);
        Tuner::defaults('static');
        $this->app->singleton(Tuner::class);
        if ($this->app->runningInConsole()) {
            config(['console.only' => true, 'app.name' => 'Console']);
        }
    }

    public function boot(Tuner $tuner): void
    {
        $tuner->tune();
        $this->app->make(Tuner::class)->tune();
        DB::setDefaultConnection('mysql');
        $this->app->setLocale('da');
        URL::forceScheme('https');
        $this->app->booted(function (): void {
            config(['after.boot' => 'booted']);
        });
    }
}
