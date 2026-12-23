<?php

namespace App;

use Prophecy\Argument;
use Prophecy\Prophet;

function prophecies(): void
{
    $prophet = new Prophet();
    $mailer = $prophet->prophesize(Mailer::class);
    $method = $mailer->send(Argument::any());
    $willing = $mailer->send('a@example.com')->willReturn(true);
    $counted = $mailer->sent()->willReturn(4);
    $revealed = $mailer->reveal();
    $sent = $revealed->send('a@example.com');
    $count = $revealed->sent();
    $notified = (new Account())->notify($revealed);
    $called = $mailer->sent()->shouldHaveBeenCalled();
}

function extended(): void
{
    $prophet = new Prophet();
    $account = $prophet->prophesize(Account::class);
    $email = $account->email()->willReturn('x');
    $object = $account->reveal();
    $text = $object->email();
    $both = $prophet->prophesize()->willExtend(Account::class);
    $implementing = $prophet->prophesize(Account::class)->willImplement(Mailer::class);
    $double = $implementing->reveal();
    $any = $prophet->prophesize();
    $dummy = $any->reveal();
}
