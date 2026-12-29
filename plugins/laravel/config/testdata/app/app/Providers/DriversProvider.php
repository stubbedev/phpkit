<?php

namespace App\Providers;

use Illuminate\Support\Facades\App;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Broadcast;
use Illuminate\Support\Facades\Concurrency;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Password;
use Illuminate\Support\Facades\Queue;
use Illuminate\Support\Facades\Session;
use Illuminate\Support\ServiceProvider;

class DriversProvider extends ServiceProvider
{
    public function boot(): void
    {
        App::setFallbackLocale('nb');
        Auth::shouldUse('web');
        Password::setDefaultDriver('others');
        Broadcast::setDefaultDriver('log');
        Queue::setDefaultDriver('sync');
        Log::setDefaultDriver('stderr');
        Session::setDefaultDriver('array');
        Mail::setDefaultDriver('log');
        Concurrency::setDefaultInstance('sync');
    }
}
