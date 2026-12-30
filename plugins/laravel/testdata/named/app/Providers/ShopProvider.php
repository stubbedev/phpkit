<?php

namespace App\Providers;

use App\View\Components\Alert;
use Illuminate\Support\Facades\Blade;
use Illuminate\Support\Facades\View;
use Illuminate\Support\ServiceProvider;
use Shop\View\Components\Forms\TextInput;

class ShopProvider extends ServiceProvider
{
    public function boot(): void
    {
        Blade::component('notice', Alert::class);
        Blade::component(Alert::class, prefix: 'my');
        Blade::component('shop.cart', 'basket');
        Blade::components([TextInput::class, Alert::class => 'warning'], 'all');
        Blade::anonymousComponentNamespace('shop.parts', 'parts');
        Blade::anonymousComponentPath(resource_path('extra'), 'extra');
        Blade::anonymousComponentPath(base_path('modules/plain'));
        View::addNamespace('module', [__DIR__ . '/../../modules/views']);
        $this->loadViewComponentsAs('kit', [Alert::class, 'text' => TextInput::class]);
    }
}
