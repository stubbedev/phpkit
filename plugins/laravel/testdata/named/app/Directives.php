<?php

namespace App;

use Illuminate\Support\Facades\Blade;
use Illuminate\View\Compilers\BladeCompiler;

class Directives
{
    public function boot(BladeCompiler $blade): void
    {
        Blade::if('partner', fn (): bool => true);
        $blade->directive('money', fn (string $of): string => $of);
    }
}
