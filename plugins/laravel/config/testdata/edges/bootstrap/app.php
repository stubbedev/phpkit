<?php

use Edges\Providers\AllProviders;
use Edges\Providers\FlowProvider;
use Edges\Providers\WritesProvider;
use Illuminate\Foundation\Application;

return Application::configure(basePath: dirname(__DIR__))
    ->withProviders([AllProviders::class, FlowProvider::class, WritesProvider::class], withBootstrapProviders: false)
    ->create()
    ->dontMergeFrameworkConfiguration();
