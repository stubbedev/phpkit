<?php

use Shop\Order;

beforeAll(function () {});

describe(Order::class, function () {
    beforeEach(fn () => null);

    it('has a total', function () {
        expect((new Order())->total())->toBe(0);
    });
    it('has a total', fn () => expect(1)->toBe(1));
    xit('is for later');

    context('when empty', function () {
        foreach ([1, 2] as $count) {
            its("count is $count", function () {});
        }
    });

    context('when empty', function () {
        fit('is again', function () {});
    });

    it('is ' . getenv('HOME'), function () {});
});

it('stands alone', function () {});
