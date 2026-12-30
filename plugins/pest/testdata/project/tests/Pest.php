<?php

use Tests\TestCase;

pest()->extend(TestCase::class)->group('feature')->beforeEach(function () {
})->in('Feature');

uses()->group('shop')->in(__DIR__.'/Feature/Sh*');

dataset('weights', ['light' => [1], 'heavy' => [100]]);
