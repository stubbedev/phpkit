<?php

namespace Tests\api;

use Codeception\Attribute\Before;
use Codeception\Attribute\DataProvider;
use Codeception\Attribute\Depends;
use Codeception\Attribute\Examples;
use Codeception\Attribute\Group;
use PHPUnit\Framework\Attributes\CoversMethod;
use Shop\Order;

abstract class AccountCest
{
    public function _before(): void {}

    public function seeHTTPError(): void {}
}

/** @group account */
#[Group('api')]
#[CoversMethod(Order::class, 'total')]
class LoginCest extends AccountCest
{
    public function __construct() {}

    public function _failed(): void {}

    #[Group('slow')]
    #[Before('open')]
    public function signIn($I): void
    {
        $I->wantTo('sign in as a member');
    }

    #[Depends('signIn', 'Tests\api\Member\ProfileCest:show')]
    #[Examples('a', 'b')]
    #[Examples('c', 'd')]
    public function signOut($I): void
    {
        $I->wantToTest("signing out");
    }

    /**
     * @depends signIn
     * @example ["x"]
     * @example ["y"]
     * @group slow
     */
    public function stay(): void {}

    #[DataProvider('members')]
    #[Group(self::class)]
    public function visit(): void {}

    protected function open(): void {}

    private function members(): array
    {
        return [['a'], ['b']];
    }
}

final class Helper {}
