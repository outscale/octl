## octl iaas vm create

Creates virtual machines (VMs), and then launches them.

### Synopsis

Creates virtual machines (VMs), and then launches them.

This action enables you to create a specified number of VMs using an OUTSCALE machine image (OMI) that you are allowed to use, and then to automatically launch them.

The VMs remain in the `pending` state until they are created and ready to be used. Once automatically launched, they are in the `running` state.

To check the state of your VMs, call the [ReadVms](#readvms) method.

The metadata server enables you to get the public key provided when the VM is launched. Official OMIs contain a script to get this public key and put it inside the VM to provide secure access without password.

If not specified, the security group used by the service is the default one.


**[NOTE]**

When you attach a security group to a VM, it is actually attached to the primary network interface of the VM.


For more information, see [About VMs](https://docs.outscale.com/en/userguide/About-VMs.html).

> alias for CreateVms

```
octl iaas vm create [flags]
```

### Options

```
      --action-on-next-boot-secure-boot string                One action to perform on the next boot of the VM.
                                                              Possible values: disable, enable, none, restore-factory-keys, setup-mode
      --boot-mode string                                      Information about the boot mode of the VM.
                                                              Possible values: legacy, uefi
      --boot-on-creation                                      If true, the VM is started on creation.
      --bsu-optimized                                         This parameter is not available.
      --client-token string                                   A unique identifier which enables you to manage the idempotency.
      --deletion-protection                                   If true, you cannot delete the VM unless you change this parameter back to false.
  -h, --help                                                  help for create
      --image-id string                                       [REQUIRED] The ID of the OMI used to create the VM.
      --initiated-shutdown-behavior string                    The VM behavior when you stop it.
      --keypair-name string                                   The name of the keypair.
      --max-vm-count int                                      The maximum number of VMs you want to create.
      --min-vm-count int                                      The minimum number of VMs you want to create.
      --nested-virtualization                                 (dedicated tenancy only) If true, nested virtualization is enabled.
      --nic-delete-on-vm-deletion                             If true, the NIC is deleted when the VM is terminated.
      --nic-description string                                The description of the NIC, if you are creating a NIC when creating the VM.
      --nic-device-number int                                 The index of the VM device for the NIC attachment (between 0 and 7, both included).
      --nic-id string                                         The ID of the NIC, if you are attaching an existing NIC when creating a VM.
      --nic-private-ip string                                 A private IP for the NIC.
      --nic-private-ip-is-primary                             If true, the IP is the primary private IP of the NIC.
      --nic-secondary-private-ip-count int                    The number of secondary private IPs, if you create a NIC when creating a VM.
      --nic-security-group-id strings                         One or more IDs of security groups for the NIC, if you create a NIC when creating a VM.
      --nic-subnet-id string                                  The ID of the Subnet for the NIC, if you create a NIC when creating a VM.
      --performance string                                    The performance of the VM.
                                                              Possible values: high, highest, medium
      --placement-subregion string                            The name of the Subregion.
      --placement-tenancy string                              The tenancy of the VM (default, dedicated, or a dedicated group ID).
      --private-ip strings                                    One or more private IPs of the VM.
      --security-group strings                                One or more names of security groups for the VMs.
      --security-group-id strings                             One or more IDs of security group for the VMs.
      --shutdown-behavior-configuration-guest-action string   The action performed by the orchestrator when the VM is shut down from the guest operating system.
                                                              Possible values: stop, terminate
      --shutdown-behavior-configuration-host-action string    The action performed by the orchestrator when the VM is shut down due to a host infrastructure failure.
                                                              Possible values: restart, stop
      --subnet-id string                                      The ID of the Subnet in which you want to create the VM.
      --tpm-enabled                                           If true, a virtual Trusted Platform Module (vTPM) is enabled on the VM.
      --type string                                           The type of VM.
      --user-data string                                      The file storing the data or script used to add a specific configuration to the VM (max size 500 KiB).
      --volume-delete-on-vm-deletion                          If set to true, the volume is deleted when terminating the VM.
      --volume-device-name string                             The device name for the volume.
      --volume-iops int                                       The number of I/O operations per second (IOPS).
      --volume-no-device string                               Removes the device which is included in the block device mapping of the OMI.
      --volume-size int                                       The size of the volume, in gibibytes (GiB).
      --volume-snapshot-id string                             The ID of the snapshot used to create the volume.
      --volume-type string                                    The type of the volume.
                                                              Possible values: gp2, io1, standard
      --volume-virtual-device-name string                     The name of the virtual device (ephemeralN).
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

* [octl iaas vm](octl_iaas_vm.md)	 - Manage Vm resources

