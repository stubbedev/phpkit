<?php

namespace App\Modules\Billing\Providers;

use App\Modules\ModuleServiceProvider;
use App\View\Components\Alert;

class BillingProvider extends ModuleServiceProvider
{
    protected string $prefix = 'billing';

    protected static function basePath(): string
    {
        $dir = dirname(__DIR__);

        return $dir;
    }

    protected function viewNamespace(): string
    {
        return 'billing';
    }

    protected function components(): array
    {
        return [Alert::class];
    }
}
