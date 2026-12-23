<?php

return [
    'service_manager' => [
        'aliases' => ['mail' => App\Mailer::class, 'post' => 'mail'],
        'factories' => ['clock' => App\ClockFactory::class, App\Mailer::class => Laminas\ServiceManager\Factory\InvokableFactory::class],
        'invokables' => ['report' => App\Report::class],
    ],
];
