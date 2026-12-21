<?php
namespace App\Providers;

use App\Services\Clock;
use App\Services\Mailer;
use App\Services\SmtpMailer;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->app->singleton('clock', fn () => new Clock());
        $this->app->bind(Mailer::class, SmtpMailer::class);
    }
}
