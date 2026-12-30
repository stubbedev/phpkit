<?php

namespace Shop\Tests;

use Behat\Behat\Context\Context;
use Behat\Hook\AfterScenario;
use Behat\Hook\BeforeFeature;
use Behat\Hook\BeforeSuite;

trait Recording
{
    #[AfterScenario('@slow')]
    public function record(): void {}
}

abstract class Base implements Context
{
    #[BeforeSuite]
    public static function boot(): void {}
}

final class ShopContext extends Base
{
    use Recording;

    #[BeforeFeature]
    public static function fill(): void {}

    /** @AfterStep */
    public function look(): void {}

    /** @Given there is a shop */
    public function shop(): void {}
}

final class Unrelated
{
    #[BeforeFeature]
    public static function fill(): void {}
}
