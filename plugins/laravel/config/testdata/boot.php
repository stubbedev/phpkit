<?php

[, $root, $vendor, $cache] = $argv;
$_ENV['APP_SERVICES_CACHE'] = $_SERVER['APP_SERVICES_CACHE'] = $cache;
$loader = require "$vendor/autoload.php";
$autoload = json_decode(file_get_contents("$root/composer.json"), true)['autoload'];
foreach ($autoload['psr-4'] as $prefix => $dir) {
    $loader->addPsr4($prefix, "$root/$dir");
}
foreach ($autoload['files'] ?? [] as $file) {
    require "$root/$file";
}
$app = require "$root/bootstrap/app.php";
try {
    $app->make(Illuminate\Contracts\Console\Kernel::class)->bootstrap();
} catch (Throwable $e) {
    echo $e;
    exit(1);
}
echo "<?php return ", var_export(config()->all(), true), ";";
