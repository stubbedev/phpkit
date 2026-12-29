<?php

return [
    'acme/alpha' => ['providers' => [Alpha\AlphaServiceProvider::class]],
    'acme/beta' => ['providers' => [Beta\Providers\BetaServiceProvider::class, Beta\NamedServiceProvider::class]],
];
