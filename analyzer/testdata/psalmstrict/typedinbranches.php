<?php

namespace TypedInBranches;

function a1(\Iterator $given): void
{
        if (\is_resource($input = $given->current())) {
            stream_set_blocking($input, false);
        } else {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a2(\Iterator $given): void
{
        if (!\is_resource($input = $given->current())) {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a3(\Iterator $given): void
{
        if (\is_resource($input = $given->current())) {
            return;
        }
        if (!\is_string($input)) {
            $input = 'b';
        }
        echo $input;
}

function a4(\Iterator $given): void
{
        if (\is_resource($input = $given->current())) {
            echo 'a';
        }
        if (!\is_string($input)) {
            $input = 'b';
        }
        echo $input;
}

function a5(\Iterator $given): void
{
        if (\is_resource($input = $given->current())) {
            return;
        } elseif (!\is_string($input)) {
            $input = 'b';
        }
        echo $input;
}

function a6(\Iterator $given): void
{
        $input = $given->current();
        if (rand(0, 1) === 1) {
            echo 'a';
        } else {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a7(\Iterator $given): void
{
        $input = $given->current();
        if (rand(0, 1) === 1) {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        } else {
            $input = 'a';
        }
}

function a8(\Iterator $given): void
{
        while (($input = $given->current()) !== null) {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a9(\Iterator $given): void
{
        if (\is_resource($input = $given->current())) {
            return;
        } else if (!\is_string($input)) {
            $input = 'b';
        }
        echo $input;
}

function b0(\Iterator $given): void
{
        if (rand(0, 1) === 1) {
            echo 'a';
        } elseif (\is_resource($input = $given->current())) {
            stream_set_blocking($input, false);
        } else {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function b1(\Iterator $given): void
{
        if (rand(0, 1) === 1) {
            echo 'a';
        } elseif (!\is_resource($input = $given->current())) {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a1x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        if (\is_resource($input = $given->current())) {
            stream_set_blocking($input, false);
        } else {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a2x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        if (!\is_resource($input = $given->current())) {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a3x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        if (\is_resource($input = $given->current())) {
            return;
        }
        if (!\is_string($input)) {
            $input = 'b';
        }
        echo $input;
}

function a4x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        if (\is_resource($input = $given->current())) {
            echo 'a';
        }
        if (!\is_string($input)) {
            $input = 'b';
        }
        echo $input;
}

function a5x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        if (\is_resource($input = $given->current())) {
            return;
        } elseif (!\is_string($input)) {
            $input = 'b';
        }
        echo $input;
}

function a6x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        $input = $given->current();
        if (rand(0, 1) === 1) {
            echo 'a';
        } else {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a7x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        $input = $given->current();
        if (rand(0, 1) === 1) {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        } else {
            $input = 'a';
        }
}

function a8x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        while (($input = $given->current()) !== null) {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function a9x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        if (\is_resource($input = $given->current())) {
            return;
        } else if (!\is_string($input)) {
            $input = 'b';
        }
        echo $input;
}

function b0x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        if (rand(0, 1) === 1) {
            echo 'a';
        } elseif (\is_resource($input = $given->current())) {
            stream_set_blocking($input, false);
        } else {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}

function b1x(\Iterator $given): void
{
        $input = 0;
        echo $input;
        if (rand(0, 1) === 1) {
            echo 'a';
        } elseif (!\is_resource($input = $given->current())) {
            if (!\is_string($input)) {
                $input = 'b';
            }
            echo $input;
        }
}
