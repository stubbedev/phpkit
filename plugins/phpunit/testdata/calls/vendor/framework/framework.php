<?php

namespace PHPUnit\Framework { abstract class TestCase { protected function setUp(): void {} } }

namespace PHPUnit\Framework\Attributes {
    #[\Attribute] class Test {}
    #[\Attribute] class Before {}
    #[\Attribute] class DataProvider { public function __construct(string $methodName) {} }
}
