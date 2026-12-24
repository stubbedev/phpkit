<?php

namespace App\Http;

use App\Models\Bill;
use App\Models\Note;
use App\Models\Owner;
use App\Models\Token;

function attributes(Note $note, Token $token): void
{
    $type1 = $note->id;
    $type2 = $note->at;
    $type3 = $note->pinned;
    $owners = $note->owners;
    $type4 = $note->created_at;
    $type5 = $note->nick;
    $type6 = $note->short;
    $type7 = $note->untyped;
    $type8 = $note->written;
    $type9 = $note->absent;
    $type10 = $token->id;
}

function relations(Note $note, Owner $owner): void
{
    $type11 = $note->owner;
    $type12 = $note->owner();
    $type13 = $note->tags;
    $type14 = $note->tags();
    $type15 = $note->firstTag;
    $type16 = $owner->notes;
}

function events(): void
{
    Note::deleted(function ($note) {
        $type17 = $note;
    });
    Note::updating(function (Note $note) {
        $type18 = $note;
    });
}

function factories(): void
{
    $factory = Note::factory();
    $states = $factory->state([]);
    $counted = Note::factory(3);
    $counted->hasTags();
    $type19 = Note::factory()->hasTags(3);
    $type20 = Note::factory()->forOwner();
    $type21 = Note::factory()->hasTags(3)->create();
}

function loaded(Bill $bill): void
{
    $key = $bill->id;
    $reference = $bill->reference;
    $amount = $bill->amount;
    $paid = $bill->paid;
}
