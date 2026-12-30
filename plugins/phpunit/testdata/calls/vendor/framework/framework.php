<?php

namespace PHPUnit\Framework {
    abstract class TestCase
    {
        protected function setUp(): void {}
        protected function once(): object { return new \stdClass(); }
        protected function createMock(string $class): MockObject\MockObject { throw new \Exception(); }
        protected function createPartialMock(string $class, array $methods): MockObject\MockObject { throw new \Exception(); }
        protected function getMockBuilder(string $class): MockObject\MockBuilder { throw new \Exception(); }
    }
}

namespace PHPUnit\Framework\MockObject {
    interface Stub {}
    interface MockObject extends Stub { public function expects(object $rule): InvocationMocker; }
    interface InvocationMocker { public function method(string $name): static; }
    class MockBuilder { public function onlyMethods(array $methods): static { return $this; } public function getMock(): MockObject { throw new \Exception(); } }
}

namespace PHPUnit\Framework\Attributes {
    #[\Attribute] class Test {}
    #[\Attribute] class Before {}
    #[\Attribute] class DataProvider { public function __construct(string $methodName) {} }
}
