<?php

uses(Tests\Feature\Shop\Orders::class);

test('it is ordered', function (int $number) {
    expect($number)->toBe(3);
})->with('numbers');
