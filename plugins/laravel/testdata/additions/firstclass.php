<?php
namespace Added;

use Illuminate\Database\Query\Builder;

$add = Builder::macro(...);
$add('nothing', fn (): int => 1);
