<?php
namespace Added;

use Illuminate\Database\Eloquent\Builder;

$add = 'macro';
Builder::$add('nothing', fn (): int => 1);
