<?php

namespace Open\Providers;

use Illuminate\Support\ServiceProvider;

class OpenProvider extends ServiceProvider
{
    /** @var callable(): void */
    public static $hook = 'time';

    public function register(): void
    {
        config(['open.known' => true]);
        call_user_func(self::$hook);
        $method = 'on' . PHP_OS_FAMILY;
        if (method_exists($this, $method)) {
            $this->$method();
        }
    }

    public function boot(): void
    {
        $this->app->terminating(function (): void {
            (self::$hook)();
        });
    }

    public function onLinux(): void
    {
        config(['open.family' => 'Linux']);
    }
}
