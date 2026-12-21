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
        $this->app->bind('mail', Mailer::class);
        $this->app->bind('loop', 'pool');
        $this->app->bind('pool', 'loop');
        $this->app->instance('version', '1.0');
        $this->app->instance('disputed', new Clock());
        $this->app->bind('disputed', fn () => new SmtpMailer());
        $this->app->singleton('decorated', fn () => new Clock());
        $this->app->extend('decorated', fn ($clock) => new SmtpMailer($clock));
        $this->app->bind('declared', fn (): Clock => $this->clock());
        $this->app->bind('promised', fn (): Mailer => new SmtpMailer());
        $this->app->bind('unseen', fn (): \App\Services\Ledger => $this->ledger());
        $this->app->scoped('scoped', Clock::class);
        $this->app->extend('scoped', fn ($clock) => $clock);
        $this->app->when([Mailer::class, SmtpMailer::class])->needs('clock')->give(Clock::class);
        $this->app->when(\App\Services\Ledger::class)->needs('$rate')->give(fn () => 1);
    }
}
