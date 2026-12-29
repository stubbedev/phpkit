<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;

class ComputedProvider extends ServiceProvider
{
    public function boot(): void
    {
        config(['computed.' . gethostname() => true]);
        config(['computed.value' => random_int(1, 6), 'computed.time' => (string) time()]);
    }
}
