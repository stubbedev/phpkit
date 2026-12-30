<?php

use Behat\Config\Config;
use Behat\Config\Profile;
use Behat\Config\Suite;
use Shop\Tests\ShopContext;

$suite = new Suite('orders');
$suite->withContexts(ShopContext::class)->withPaths('%paths.base%/features/orders.feature');

$default = (new Profile('default'))
    ->withSuite($suite)
    ->withSuite((new Suite('members', ['paths' => [__DIR__ . '/features/members']]))->withContexts(ShopContext::class));

return (new Config())
    ->import(['shared/more.php'])
    ->withProfile($default)
    ->withProfile((new Profile('other'))->withSuite(new Suite('none')));
