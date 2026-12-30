<?php

namespace App\Modules\Stock\Providers;

use App\Modules\ModuleServiceProvider;

class StockProvider extends ModuleServiceProvider
{
    public function boot(): void
    {
        $this->prefix = config('stock.prefix');
        parent::boot();
    }

    protected static function basePath(): string
    {
        return __DIR__ . '/..';
    }

    protected function viewNamespace(): string
    {
        return strtolower('STOCK');
    }

    protected function components(): array
    {
        return ['Unknown\Prefix'];
    }
}
