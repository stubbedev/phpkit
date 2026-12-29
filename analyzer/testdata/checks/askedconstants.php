<?php

namespace Checks\AskedConstants;

function sets(): string
{
    if (\defined('CHECKS_ASKED_LOADED') && \CHECKS_ASKED_LOADED) {
        return 'loaded';
    }
    \define('CHECKS_ASKED_LOADED', true);

    return 'loads';
}

function loaded(): string
{
    if (\defined('CHECKS_ASKED_LOADED') && \CHECKS_ASKED_LOADED) {
        return 'yes';
    }

    return 'no';
}

function skips(): void
{
    if (\defined('CHECKS_ASKED_MODE')) {
        return;
    }
    \define('CHECKS_ASKED_MODE', 'fast');
}

function fast(): bool
{
    return \CHECKS_ASKED_MODE === 'fast';
}

function plain(): void
{
    \define('CHECKS_ASKED_PLAIN', true);
}

function always(): string
{
    if (\CHECKS_ASKED_PLAIN) {
        return 'yes';
    }

    return 'no';
}
