<?php

namespace App;

use Mockery;

function mocks(): void
{
    $mailer = Mockery::mock(Mailer::class);
    $expectation = $mailer->shouldReceive('send')->with('a@example.com')->andReturn(true);
    $sent = $mailer->send('a@example.com');
    $notified = (new Account())->notify($mailer);
    $never = $mailer->shouldNotReceive('sent');
}

function spies(): void
{
    $spy = Mockery::spy(Account::class);
    $email = $spy->email();
    $received = $spy->shouldHaveReceived('email');
    $spy->shouldNotHaveReceived('notify');
    $ignoring = Mockery::mock(Account::class)->shouldIgnoreMissing();
}

function kinds(): void
{
    $partial = Mockery::mock(Account::class . '[email]', ['b@example.com']);
    $stubbed = $partial->allows(['email' => 'c@example.com']);
    $email = $partial->email();
    $several = Mockery::mock('App\Mailer, Countable');
    $pair = Mockery::mock(Mailer::class, \Countable::class);
    $bare = Mockery::mock();
    $made = Mockery::mock(Account::class, ['d@example.com'])->makePartial();
    $own = $made->email();
    $withArgs = Mockery::mock(Account::class, ['c@example.com']);
}

function higher(): void
{
    $mailer = Mockery::mock(Mailer::class);
    $allows = $mailer->allows();
    $allowed = $mailer->allows()->send('a');
    $named = $mailer->allows('sent')->andReturns(3);
    $count = $mailer->sent();
    $expects = $mailer->expects('send');
    $any = Mockery::any();
    $on = Mockery::on(fn (mixed $value): bool => true);
}
