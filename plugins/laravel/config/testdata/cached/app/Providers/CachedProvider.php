<?php

namespace Cached\Providers;

use Illuminate\Support\ServiceProvider;

class CachedProvider extends ServiceProvider
{
    public function register(): void
    {
        $this->mergeConfigFrom(dirname(__DIR__, 2) . '/config/cached.php', 'merged');
        config(['cached.written' => $this->app->configurationIsCached() ? 'cached' : 'read']);
        if ($this->app->configurationIsCached()) {
            return;
        }
        config(['cached.not' => true]);
    }
}
