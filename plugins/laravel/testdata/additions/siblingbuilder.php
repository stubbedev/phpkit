<?php
namespace Added;

use App\Builders\PageBuilder;

PageBuilder::macro('nothing', fn (): int => 1);
