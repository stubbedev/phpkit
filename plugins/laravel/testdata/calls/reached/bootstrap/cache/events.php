<?php

return [
    'App\\Providers\\EventServiceProvider' => [
        'App\\Events\\OrderPacked' => ['App\\Listeners\\Pack@packed'],
    ],
];
