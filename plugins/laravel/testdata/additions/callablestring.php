<?php
namespace Added;

use Illuminate\Database\Eloquent\Builder;

array_map(Builder::class . '::macro', ['nothing'], [fn (): int => 1]);
