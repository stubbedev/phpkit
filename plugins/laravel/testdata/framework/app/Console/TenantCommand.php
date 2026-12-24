<?php

namespace App\Console;

use Illuminate\Console\Command;
use Illuminate\Support\Facades\Artisan;

class TenantCommand extends Command
{
    public function handle(): void
    {
        Artisan::call('migrate', ['--path' => 'database/tenant']);
    }
}
