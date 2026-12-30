<?php

namespace App\Providers;

use Illuminate\Support\Facades\View;
use Illuminate\Support\ServiceProvider;

class ViewProvider extends ServiceProvider
{
    public function boot(): void
    {
        View::addLocation(base_path('more'));
        $this->loadViewsFrom(base_path('kits/views'), 'kit');
        $this->loadViewsFrom(env('KITS'), 'far');
    }
}
