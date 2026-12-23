<?php

return [
    'service_manager' => [
        'aliases' => ['mail' => App\Mailer::class, 'post' => 'mail'],
        'factories' => ['clock' => App\ClockFactory::class],
    ],
];
