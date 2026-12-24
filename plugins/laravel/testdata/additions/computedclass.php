<?php
namespace Added;

use Illuminate\Database\Query\Builder;

$class = Builder::class;
$class::macro('nothing', fn (): int => 1);
