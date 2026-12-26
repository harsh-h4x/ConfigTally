# Change review workflow

ConfigTally compares JSON configuration and reports drift. This workflow keeps a review focused on intent, risk and evidence rather than on raw file differences.

## Prepare the comparison

1. Export or copy the baseline and candidate configuration from the same environment type.
2. Remove secrets before the files enter a pull request, ticket or CI artefact. Prefer a redacted export that keeps key names and value types.
3. Run ConfigTally locally or in CI with the policy that matches the environment.
4. Save the report with the change record so reviewers can see the exact result that was approved.

## Review the report

Group findings into expected changes, unexpected changes and items that need an owner decision. For each unexpected change, record whether it should be reverted, accepted as the new baseline or covered by a policy update. Pay special attention to removed keys, changed endpoints, wider permissions and values that differ between environments without a clear reason.

## Close the change

After deployment, run the comparison again against the approved candidate. A clean result shows that the deployed configuration matches the reviewed intent. If drift remains, link it to a follow-up task with an owner and a date instead of leaving it only in a CI log.
