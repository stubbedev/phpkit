<?php
namespace Added;

use Illuminate\Database\Eloquent\Builder;

call_user_func([Builder::class, 'macro'], 'nothing', fn (): int => 1);
