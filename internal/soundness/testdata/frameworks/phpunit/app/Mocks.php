<?php

namespace App;

use PHPUnit\Framework\Attributes\AllowMockObjectsWithoutExpectations;
use PHPUnit\Framework\TestCase;

#[AllowMockObjectsWithoutExpectations]
final class Mocks extends TestCase
{
    public function testMocks(): void
    {
        $mailer = $this->createMock(Mailer::class);
        $method = $mailer->expects($this->any())->method('send');
        $returning = $method->willReturn(true);
        $sent = $mailer->send('x');
        $count = $mailer->sent();
        $account = new Account();
        $notified = $account->notify($mailer);
        $mocked = $this->createMock(Account::class);
        $email = $mocked->email();
    }

    public function testStubs(): void
    {
        $stub = $this->createStub(Mailer::class);
        $configured = $this->createConfiguredMock(Mailer::class, ['sent' => 3]);
        $sent = $configured->sent();
        $static = self::createStub(Account::class);
        $partial = $this->createPartialMock(Account::class, ['email']);
        $email = $partial->email();
        $built = $this->getMockBuilder(Account::class)->disableOriginalConstructor()->onlyMethods(['email'])->getMock();
        $both = $this->createMockForIntersectionOfInterfaces([Mailer::class, \Countable::class]);
        $counted = $both->count();
        $pair = $this->createStubForIntersectionOfInterfaces([Mailer::class, \Countable::class]);
        $sentToo = $pair->sent();
    }
}
