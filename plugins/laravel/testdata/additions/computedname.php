<?php
namespace Added;

use Illuminate\Database\Eloquent\Builder;

foreach (['nothing', 'absent'] as $name) {
    Builder::macro($name, fn (): int => 1);
}
