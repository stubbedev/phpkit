<?php

namespace App\Providers;

use App\Events\OrderPaid;
use Illuminate\Support\ServiceProvider;

class LateProvider extends ServiceProvider
{
    public function register(): void
    {
    }

    public function when(): array
    {
        return [OrderPaid::class];
    }
}
