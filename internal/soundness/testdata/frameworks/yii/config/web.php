<?php

return [
    'id' => 'library',
    'basePath' => dirname(__DIR__),
    'container' => [
        'definitions' => [
            'gateway' => ['class' => App\Payments::class],
        ],
        'singletons' => [
            App\Gateway::class => App\Payments::class,
        ],
    ],
    'components' => [
        'db' => ['class' => yii\db\Connection::class, 'dsn' => 'sqlite::memory:'],
        'request' => ['cookieValidationKey' => 'key', 'scriptFile' => __FILE__, 'scriptUrl' => '/index.php'],
        'user' => ['identityClass' => App\Person::class, 'enableSession' => false],
        'payments' => ['class' => App\Payments::class, 'currency' => 'EUR'],
    ],
];
