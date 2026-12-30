<?php

namespace App\Modules\Quiet;

use App\Modules\ModuleServiceProvider;

class QuietProvider extends ModuleServiceProvider
{
    public function boot(): void
    {
    }

    protected static function basePath(): string
    {
        return __DIR__;
    }

    protected function viewNamespace(): string
    {
        return 'quiet';
    }
}
