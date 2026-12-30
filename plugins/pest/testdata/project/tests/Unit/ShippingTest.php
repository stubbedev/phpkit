<?php

use App\Rounds;
use App\Shipping;

use function App\total;

covers(Shipping::class);

beforeAll(function () {
});

beforeEach(function () {
    $this->shipping = new Shipping();
})->group('unit');

afterEach(fn () => null);

it('costs what it_weighs', function () {
    expect($this->shipping->cost(1))->toBe(2);
});

test('cost depends on weight', function (int $weight) {
    expect($this->shipping->cost($weight))->toBeInt();
})->with('weights')->group(Shipping::GROUP, 'slow');

it('takes numbers', function (int $a, int $b) {
    expect($a + $b)->toBeInt();
})->with('numbers')->with(['one' => 1, 'two' => 2]);

test('needs another', function () {
    expect(true)->toBeTrue();
})->depends('it costs what it_weighs')->coversNothing();

todo('ships by sea');

describe('rounding', function () {
    beforeEach(function () {
    });

    it('rounds up', function () {
        expect(true)->toBeTrue();
    })->coversTrait(Rounds::class);

    describe('down', function () {
        it('rounds (down)', function () {
            expect(true)->toBeTrue();
        })->repeat(2);

        it('comes after', function () {
            expect(true)->toBeTrue();
        })->depends('it rounds (down)');
    })->group('down');
})->group('rounding');

foreach (['éclair', 'tarte'] as $cake) {
    it("bakes a {$cake}", function () {
        expect(true)->toBeTrue();
    });
}

foreach (glob(__DIR__.'/*.none') as $file) {
    it("reads {$file}", function () {
        expect(true)->toBeTrue();
    });
}

if (PHP_VERSION_ID > 80000) {
    it('runs on a new release', fn () => expect(total(1))->toBe(1))->covers('App\total');
}
