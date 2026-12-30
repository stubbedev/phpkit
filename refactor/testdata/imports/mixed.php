<?php

declare(strict_types=1);

namespace App\Reports;

use function strlen;
use App\Support\Labels;
use App\Models\User;
use const PHP_EOL;
use App\Models\Level;
use App\Models\Admin as Chief;
use App\Reports\Neighbour;
use function App\label;

/**
 * @param Level $level
 */
function shown(User $user, mixed $level): string
{
    return strlen($user->name) . PHP_EOL . Neighbour::class . label($user, $level);
}
