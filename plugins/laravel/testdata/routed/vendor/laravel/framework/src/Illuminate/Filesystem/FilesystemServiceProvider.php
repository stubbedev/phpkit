<?php

namespace Illuminate\Filesystem;

use Illuminate\Support\Facades\Route;
use Illuminate\Support\ServiceProvider;

class FilesystemServiceProvider extends ServiceProvider
{
    public function register()
    {
        $this->app->singleton('filesystem', fn () => null);
    }

    protected function serveFiles($disk, $uri)
    {
        Route::get($uri, fn () => null)->where('path', '.*')->name('storage.'.$disk);
    }
}
