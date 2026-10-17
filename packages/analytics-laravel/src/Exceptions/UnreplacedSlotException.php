<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Exceptions;

/**
 * A `:scc_auth_<n>` predicate token survived the fill — either the slots
 * manifest does not declare it, or the extracted predicate was empty. Running
 * with an unfilled token is worse than refusing: the Go value gate proved an
 * unbound named parameter silently binds NULL and returns a wrong answer
 * without erroring.
 */
final class UnreplacedSlotException extends AnalyticsException
{
    public function __construct(string $queryId, string $token)
    {
        parent::__construct("Query [{$queryId}] carries predicate token {$token} that could not be filled.");
    }

    public function errorCode(): string
    {
        return 'unreplaced_slot';
    }
}
