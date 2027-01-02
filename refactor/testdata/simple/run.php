<?php

declare(strict_types=1);

set_error_handler(static function (int $level, string $message): bool {
    echo "warned: $message\n";

    return true;
});
foreach (['Magic', 'Conditions', 'Nulls', 'Loops'] as $name) {
    require __DIR__ . "/src/$name.php";
}

use App\Conditions;
use App\Loops;
use App\Nulls;

var_dump((new Conditions())->all(), (new Nulls())->all(), (new Loops())->all());
