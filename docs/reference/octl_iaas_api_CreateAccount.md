## octl iaas api CreateAccount

Creates an OUTSCALE account.

### Synopsis

Creates an OUTSCALE account.



**[IMPORTANT]**

* You need OUTSCALE credentials and the appropriate quotas to create an account via API. To get quotas, you can send an email to sales-eu@outscale.com.


For more information, see [About Your Account](https://docs.outscale.com/en/userguide/About-Your-OUTSCALE-Account.html).

```
octl iaas api CreateAccount [flags]
```

### Options

```
      --AdditionalEmails strings   One or more additional email addresses for the account.
      --City string                [REQUIRED] The city of the account owner.
      --CompanyName string         [REQUIRED] The name of the company for the account.
      --Country string             [REQUIRED] The country of the account owner.
      --CustomerId string          [REQUIRED] The ID of the customer.
      --DryRun                     If true, checks whether you have the required permissions to perform the action.
      --Email string               [REQUIRED] The main email address for the account.
      --FirstName string           [REQUIRED] The first name of the account owner.
      --JobTitle string            The job title of the account owner.
      --LastName string            [REQUIRED] The last name of the account owner.
      --MobileNumber string        The mobile phone number of the account owner.
      --PhoneNumber string         The landline phone number of the account owner.
      --StateProvince string       The state/province of the account.
      --VatNumber string           The value added tax (VAT) number for the account.
      --ZipCode string             [REQUIRED] The ZIP code of the city.
  -h, --help                       help for CreateAccount
```

### Options inherited from parent commands

```
  -A, --all-profiles               Run command on all profiles
  -c, --columns string             columns to display - [+]<title>:<jq query for content>||<title>:<jq query for content>
      --config string              Path of profile file (by default, ~/.osc/config.json)
      --dry-run                    Display the request payload that would be sent to the API without sending it
      --elapsed                    add elapsed time column when using --watch (default true)
      --filter strings             comma separated list of filters for results - name:value,name:value, alias for jq filter 'select(.name | tostring | test("value"))'
      --interval duration          interval between two watch/waitfor iterations (default 5s)
      --jq string                  jq filter
      --max-pages int              maximum number of pages a command can fetch (default 20)
      --no-upgrade                 do not check for new versions
  -O, --out-file string            redirect output to file
  -o, --output string              output format (json, yaml, table, csv, text, none)
      --payload string             JSON content for query body
      --profile strings            Profile(s) to use in profile file (by default, "default")
      --raw                        raw output (disables max-pages), default for api commands
  -s, --silent                     Hides all information messages
      --single                     convert single entry lists to a single object
      --style string               style to use for syntax-highlighting (doom-one, github, monokai, nord, paraiso, solarized) (default "github")
      --template string            JSON template file for query body
  -v, --verbose                    Verbose output
      --waitfor string             repeatedly call the API until the specified jq expression returns 1/true or a non empty result
      --waitfor-timeout duration   maximum duration of a wait (default 10m0s)
      --watch                      repeatedly call the API and display changes
  -y, --yes                        answer yes to all prompts
```

### SEE ALSO

* [octl iaas api](octl_iaas_api.md)	 - Call iaas API

