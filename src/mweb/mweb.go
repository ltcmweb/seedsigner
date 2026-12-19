package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/ltcmweb/ltcd/chaincfg"
	"github.com/ltcmweb/mwebd/sign"
)

func main() {
	resp, err := doReq(os.Args[1], os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	} else {
		resp.Serialize(os.Stdout)
	}
}

func doReq(fn string, r io.Reader) (sign.Serializer, error) {
	switch fn {
	case "Addresses":
		var req sign.AddressesRequest
		if err := req.Deserialize(r); err != nil {
			return nil, err
		}
		resp := sign.Addresses(&req, &chaincfg.MainNetParams)
		return &resp, nil
	case "AddressesPubKeyHash":
		var req sign.AddressesPubKeyHashRequest
		if err := req.Deserialize(r); err != nil {
			return nil, err
		}
		resp, err := sign.AddressesPubKeyHash(&req, &chaincfg.MainNetParams)
		if err != nil {
			return nil, err
		}
		return &resp, nil
	case "PsbtGetRecipients":
		var req sign.Psbt
		if err := req.Deserialize(r); err != nil {
			return nil, err
		}
		resp, err := sign.PsbtGetRecipients(&req, &chaincfg.MainNetParams)
		if err != nil {
			return nil, err
		}
		return &resp, nil
	case "PsbtSign":
		var req sign.PsbtSignRequest
		if err := req.Deserialize(r); err != nil {
			return nil, err
		}
		resp, err := sign.PsbtSign(&req)
		if err != nil {
			return nil, err
		}
		return resp, nil
	case "PsbtSignPubKeyHash":
		var req sign.PsbtSignPubKeyHashRequest
		if err := req.Deserialize(r); err != nil {
			return nil, err
		}
		resp, err := sign.PsbtSignPubKeyHash(&req)
		if err != nil {
			return nil, err
		}
		return resp, nil
	case "PsbtFinalize":
		var req sign.Psbt
		if err := req.Deserialize(r); err != nil {
			return nil, err
		}
		resp, err := sign.PsbtFinalize(&req)
		if err != nil {
			return nil, err
		}
		return resp, nil
	}
	return nil, errors.New("unknown function")
}
