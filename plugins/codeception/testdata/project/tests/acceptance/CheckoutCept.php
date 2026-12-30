<?php
// @group checkout
/**
 * @group slow
 * @depends Tests\api\LoginCest:signIn
 */
$I = new \stdClass();
if (false) {
    $I->wantTo('pay for an order');
}
