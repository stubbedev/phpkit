<?php

$vendorDir = __DIR__ . '/..';
$baseDir = dirname(__DIR__, 2);

return [
    'Acme\\Archived' => 'phar://' . $vendorDir . '/acme/tools.phar/src/Archived.php',
    'Acme\\Packed' => 'phar://' . '/opt/tools.phar/Packed.php',
    'Acme\\Shared' => $baseDir . '/../shared/Shared.php',
    'App\\Kernel' => $baseDir . '/app/Kernel.php',
    'App\\Models\\User' => $baseDir . '/app/Models/User.php',
    'Attribute' => $vendorDir . '/symfony/polyfill-php80/Resources/stubs/Attribute.php',
    'Legacy_Name' => '/opt/legacy/Name.php',
    'Twig\\Environment' => $vendorDir . '/twig/twig/src/Environment.php',
];
