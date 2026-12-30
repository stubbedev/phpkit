<?php

namespace Illuminate\Support\Facades;

/** @method static \Illuminate\View\View make(string $view, array $data = [], array $mergeData = []) */
class View extends Facade
{
    protected static function getFacadeAccessor() { return 'view'; }
}
