<?php

namespace App\Providers;

use App\Services\Clock;
use App\Services\FixedClock;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->app->singleton(Clock::class, FixedClock::class);
        $this->app->bind('clock', fn (): Clock => new FixedClock());
    }
}
