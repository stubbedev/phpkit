<?php

namespace Edges\Providers;

use Illuminate\Support\AggregateServiceProvider;

class AllProviders extends AggregateServiceProvider
{
    protected $providers = [FirstProvider::class, SecondProvider::class];
}
