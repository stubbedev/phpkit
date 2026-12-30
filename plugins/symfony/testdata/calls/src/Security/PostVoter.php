<?php

namespace App\Security;

use Symfony\Component\Security\Core\Authorization\Voter\Voter;

final class PostVoter extends Voter
{
    protected function supports(string $attribute, mixed $subject): bool
    {
        return $attribute === 'view';
    }

    protected function voteOnAttribute(string $attribute, mixed $subject, $token): bool
    {
        return true;
    }
}
