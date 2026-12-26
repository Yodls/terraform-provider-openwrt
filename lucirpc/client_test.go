package lucirpc_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/ORFops/terraform-provider-openwrt/lucirpc"
	"gotest.tools/v3/assert"
)

func TestClientCreateSection(t *testing.T) {
	t.Run("handles server not existing", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		close()

		// When
		_, err := client.CreateSection(
			ctx,
			"",
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "problem sending request to create section")
	})

	t.Run("makes a request to correct endpoint", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/cgi-bin/luci/rpc/uci":
				fmt.Fprintf(w, `{
					"result": true
				}`)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.CreateSection(
			ctx,
			"",
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.NilError(t, err)
	})

	t.Run("expects a 200 response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.CreateSection(
			ctx,
			"",
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "expected create section to respond with a 200")
	})

	t.Run("expects a valid JSON-RPC response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `[]`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.CreateSection(
			ctx,
			"",
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse create section response")
	})

	t.Run("returns error when get section fails", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"error": ""
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.CreateSection(
			ctx,
			"",
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "unable to create section")
	})

	t.Run("does not handle unknown stuff in result", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": 31
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.CreateSection(
			ctx,
			"",
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse create section response")
	})

	t.Run("returns section data when successful", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": true
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		got, err := client.CreateSection(
			ctx,
			"",
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.NilError(t, err)
		want := true
		assert.DeepEqual(t, got, want)
	})

	t.Run("commits changes", func(t *testing.T) {
		// Given
		ctx := context.Background()
		var committed bool
		handle := func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/cgi-bin/luci/rpc/uci":
				decoder := json.NewDecoder(r.Body)
				var body map[string]json.RawMessage
				err := decoder.Decode(&body)
				assert.NilError(t, err)
				method, ok := body["method"]
				assert.Check(t, ok)
				switch string(method) {
				case `"commit"`:
					committed = true
				}

				fmt.Fprintf(w, `{
					"result": true
				}`)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		client.CreateSection(
			ctx,
			"",
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.Check(t, committed)
	})
}

func TestClientDeleteSection(t *testing.T) {
	t.Run("handles server not existing", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		close()

		// When
		_, err := client.DeleteSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "problem sending request to delete section")
	})

	t.Run("makes a request to correct endpoint", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/cgi-bin/luci/rpc/uci":
				fmt.Fprintf(w, `{
					"result": true
				}`)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.DeleteSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.NilError(t, err)
	})

	t.Run("expects a 200 response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.DeleteSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "expected delete section to respond with a 200")
	})

	t.Run("expects a valid JSON-RPC response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `[]`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.DeleteSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse delete section response")
	})

	t.Run("returns error when get section fails", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"error": ""
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.DeleteSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "unable to delete section")
	})

	t.Run("does not handle unknown stuff in result", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": 31
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.DeleteSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse delete section response")
	})

	t.Run("returns true when successful", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": true
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		got, err := client.DeleteSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.NilError(t, err)
		want := true
		assert.DeepEqual(t, got, want)
	})

	t.Run("commits changes", func(t *testing.T) {
		// Given
		ctx := context.Background()
		var committed bool
		handle := func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/cgi-bin/luci/rpc/uci":
				decoder := json.NewDecoder(r.Body)
				var body map[string]json.RawMessage
				err := decoder.Decode(&body)
				assert.NilError(t, err)
				method, ok := body["method"]
				assert.Check(t, ok)
				switch string(method) {
				case `"commit"`:
					committed = true
				}

				fmt.Fprintf(w, `{
					"result": true
				}`)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		client.DeleteSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.Check(t, committed)
	})
}

func TestClientGetSection(t *testing.T) {
	t.Run("handles server not existing", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		close()

		// When
		_, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "problem sending request to get section")
	})

	t.Run("makes a request to correct endpoint", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/cgi-bin/luci/rpc/uci":
				fmt.Fprintf(w, `{
					"result": {}
				}`)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.NilError(t, err)
	})

	t.Run("expects a 200 response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "expected get section to respond with a 200")
	})

	t.Run("expects a valid JSON-RPC response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `[]`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse get section response")
	})

	t.Run("returns error when get section fails", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"error": ""
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "unable to get section")
	})

	t.Run("handles errors in result", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": [
					false,
					"Invalid argument"
				]
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, `incorrect config ("") and/or section (""): result from LuCI`)
	})

	t.Run("does not handle unknown stuff in result", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": 31
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse get section response")
	})

	t.Run("handles invalid response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "{}")
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.ErrorIs(t, err, lucirpc.ErrSectionNotFound)
	})

	t.Run("returns section data when successful", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": {
					".name": "section-name",
					"baz": "1",
					"foo": "bar"
				}
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		got, err := client.GetSection(
			ctx,
			"",
			"",
		)

		// Then
		assert.NilError(t, err)
		want := lucirpc.Options{
			".name": lucirpc.String("section-name"),
			"baz":   lucirpc.Boolean(true),
			"foo":   lucirpc.String("bar"),
		}
		assert.DeepEqual(t, got, want)
	})
}

func TestNewClient(t *testing.T) {
	t.Run("handles server not existing", func(t *testing.T) {
		// Given
		ctx := context.Background()

		// When
		_, err := lucirpc.NewClient(
			ctx,
			"http",
			"non.existent",
			80,
			"root",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "problem sending request to login")
	})

	t.Run("makes request to correct endpoint", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/cgi-bin/luci/rpc/auth":
				fmt.Fprintf(w, `{
					"result": "correct path"
				}`)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}
		address, port, close := newServer(t, http.HandlerFunc(handle))
		defer close()

		// When
		_, err := lucirpc.NewClient(
			ctx,
			address.Scheme,
			address.Hostname(),
			uint16(port),
			"root",
			"",
		)

		// Then
		assert.NilError(t, err)
	})

	t.Run("expects a 200 response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}
		address, port, close := newServer(t, http.HandlerFunc(handle))
		defer close()

		// When
		_, err := lucirpc.NewClient(
			ctx,
			address.Scheme,
			address.Hostname(),
			uint16(port),
			"root",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "expected login to respond with a 200")
	})

	t.Run("expects a valid JSON-RPC response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "[]")
		}
		address, port, close := newServer(t, http.HandlerFunc(handle))
		defer close()

		// When
		_, err := lucirpc.NewClient(
			ctx,
			address.Scheme,
			address.Hostname(),
			uint16(port),
			"root",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse login response")
	})

	t.Run("returns error when authentication fails", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"error": "invalid password"
			}`)
		}
		address, port, close := newServer(t, http.HandlerFunc(handle))
		defer close()

		// When
		_, err := lucirpc.NewClient(
			ctx,
			address.Scheme,
			address.Hostname(),
			uint16(port),
			"root",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "unable to login")
	})

	t.Run("handles invalid responses", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "{}")
		}
		address, port, close := newServer(t, http.HandlerFunc(handle))
		defer close()

		// When
		_, err := lucirpc.NewClient(
			ctx,
			address.Scheme,
			address.Hostname(),
			uint16(port),
			"root",
			"",
		)

		// Then
		assert.ErrorContains(t, err, "invalid login response")
	})

	t.Run("does not error when authentication succeeds", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": "abc123"
			}`)
		}
		address, port, close := newServer(t, http.HandlerFunc(handle))
		defer close()

		// When
		_, err := lucirpc.NewClient(
			ctx,
			address.Scheme,
			address.Hostname(),
			uint16(port),
			"root",
			"",
		)

		// Then
		assert.NilError(t, err)
	})
}

func TestClientUpdateSection(t *testing.T) {
	t.Run("handles server not existing", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		close()

		// When
		_, err := client.UpdateSection(
			ctx,
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "problem sending request to update section")
	})

	t.Run("makes a request to correct endpoint", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/cgi-bin/luci/rpc/uci":
				fmt.Fprintf(w, `{
					"result": true
				}`)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.UpdateSection(
			ctx,
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.NilError(t, err)
	})

	t.Run("expects a 200 response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.UpdateSection(
			ctx,
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "expected update section to respond with a 200")
	})

	t.Run("expects a valid JSON-RPC response", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `[]`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.UpdateSection(
			ctx,
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse update section response")
	})

	t.Run("returns error when get section fails", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"error": ""
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.UpdateSection(
			ctx,
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "unable to update section")
	})

	t.Run("does not handle unknown stuff in result", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": 31
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		_, err := client.UpdateSection(
			ctx,
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.ErrorContains(t, err, "unable to parse update section response")
	})

	t.Run("returns true when successful", func(t *testing.T) {
		// Given
		ctx := context.Background()
		handle := func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{
				"result": true
			}`)
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		got, err := client.UpdateSection(
			ctx,
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.NilError(t, err)
		want := true
		assert.DeepEqual(t, got, want)
	})

	t.Run("commits changes", func(t *testing.T) {
		// Given
		ctx := context.Background()
		var committed bool
		handle := func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/cgi-bin/luci/rpc/uci":
				decoder := json.NewDecoder(r.Body)
				var body map[string]json.RawMessage
				err := decoder.Decode(&body)
				assert.NilError(t, err)
				method, ok := body["method"]
				assert.Check(t, ok)
				switch string(method) {
				case `"commit"`:
					committed = true
				}

				fmt.Fprintf(w, `{
					"result": true
				}`)

			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}
		client, close := authenticatedClient(
			t,
			ctx,
			http.HandlerFunc(handle),
		)
		defer close()

		// When
		client.UpdateSection(
			ctx,
			"",
			"",
			lucirpc.Options{},
		)

		// Then
		assert.Check(t, committed)
	})
}

func authenticatedClient(
	t *testing.T,
	ctx context.Context,
	handler http.Handler,
) (*lucirpc.Client, func()) {
	t.Helper()
	handleWithAuth := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/luci/rpc/auth":
			fmt.Fprintf(w, `{
					"result": "abc123"
				}`)
		default:
			handler.ServeHTTP(w, r)
		}
	}
	address, port, close := newServer(
		t,
		http.HandlerFunc(handleWithAuth),
	)
	client, err := lucirpc.NewClient(
		ctx,
		address.Scheme,
		address.Hostname(),
		uint16(port),
		"root",
		"",
	)
	if err != nil {
		close()
		assert.NilError(t, err)
	}

	return client, close
}

func newServer(
	t *testing.T,
	handler http.Handler,
) (*url.URL, int, func()) {
	t.Helper()
	server := httptest.NewServer(handler)
	address, err := url.Parse(server.URL)
	if err != nil {
		server.Close()
		assert.NilError(t, err)
	}

	port, err := strconv.Atoi(address.Port())
	if err != nil {
		server.Close()
		assert.NilError(t, err)
	}

	return address, port, server.Close
}

func TestClientDeleteOption(t *testing.T) {
	t.Run("deletes only the option", func(t *testing.T) {
		// Given
		ctx := context.Background()
		var bodies []string
		client, close := authenticatedClient(t, ctx, recordRequests("/cgi-bin/luci/rpc/uci", `true`, &bodies))
		defer close()

		// When
		err := client.DeleteOption(ctx, "network", "peer", "preshared_key")

		// Then
		assert.NilError(t, err)
		assert.DeepEqual(t, bodies, []string{
			`{"method":"delete","params":["network","peer","preshared_key"]}`,
		})
	})

	for name, result := range map[string]string{
		"a failed result": `[false, "Entry not found"]`,
		"false":           `false`,
		"null":            `null`,
	} {
		t.Run("returns an error for "+name, func(t *testing.T) {
			// Given
			ctx := context.Background()
			var bodies []string
			client, close := authenticatedClient(t, ctx, recordRequests("/cgi-bin/luci/rpc/uci", result, &bodies))
			defer close()

			// When
			err := client.DeleteOption(ctx, "network", "peer", "preshared_key")

			// Then
			assert.ErrorContains(t, err, "delete option")
		})
	}
}

func TestClientRenewInterface(t *testing.T) {
	t.Run("renews the interface", func(t *testing.T) {
		// Given
		ctx := context.Background()
		var bodies []string
		client, close := authenticatedClient(t, ctx, recordRequests("/cgi-bin/luci/rpc/sys", `"exit=0\n"`, &bodies))
		defer close()

		// When
		err := client.RenewInterface(ctx, "wg0")

		// Then
		assert.NilError(t, err)
		assert.Equal(t, len(bodies), 1)
		assert.Assert(t, strings.Contains(bodies[0], "ubus call network.interface.wg0 renew"), bodies[0])
	})

	t.Run("ignores an interface that is not up yet", func(t *testing.T) {
		// Given
		ctx := context.Background()
		var bodies []string
		client, close := authenticatedClient(t, ctx, recordRequests("/cgi-bin/luci/rpc/sys", `"Command failed: Not found\nexit=4\n"`, &bodies))
		defer close()

		// When
		err := client.RenewInterface(ctx, "wg0")

		// Then
		assert.NilError(t, err)
	})

	t.Run("returns an error when renewing fails", func(t *testing.T) {
		// Given
		ctx := context.Background()
		var bodies []string
		client, close := authenticatedClient(t, ctx, recordRequests("/cgi-bin/luci/rpc/sys", `"Command failed: Permission denied\nexit=6\n"`, &bodies))
		defer close()

		// When
		err := client.RenewInterface(ctx, "wg0")

		// Then
		assert.ErrorContains(t, err, "Permission denied")
	})

	for _, name := range []string{"", "wg0; reboot", "$(reboot)", "wg0\nreboot", "wg0\n", "abcdefghijklmnop"} {
		t.Run(fmt.Sprintf("does not send the invalid name %q", name), func(t *testing.T) {
			// Given
			ctx := context.Background()
			var bodies []string
			client, close := authenticatedClient(t, ctx, recordRequests("/cgi-bin/luci/rpc/sys", `"exit=0\n"`, &bodies))
			defer close()

			// When
			err := client.RenewInterface(ctx, name)

			// Then
			assert.ErrorContains(t, err, "invalid interface name")
			assert.Equal(t, len(bodies), 0)
		})
	}
}

// recordRequests responds to every request to the path with the given result,
// and keeps track of the request bodies.
func recordRequests(
	path string,
	result string,
	bodies *[]string,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		*bodies = append(*bodies, strings.TrimSpace(string(body)))
		fmt.Fprintf(w, `{"result": %s}`, result)
	})
}

func TestClientCheckPassword(t *testing.T) {
	for name, test := range map[string]struct {
		results  map[string]string
		expected bool
	}{
		"password matches":        {map[string]string{"user.getpasswd": `"$5$hash"`, "user.checkpasswd": "true"}, true},
		"password does not match": {map[string]string{"user.getpasswd": `"$5$hash"`, "user.checkpasswd": "null"}, false},
		// LuCI says every password matches if there is none.
		"there is no password": {map[string]string{"user.getpasswd": "null", "user.checkpasswd": "true"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			// Given
			ctx := context.Background()
			client, close := authenticatedClient(t, ctx, respondToMethods(test.results))
			defer close()

			// When
			matches, err := client.CheckPassword(ctx, "root", "secret")

			// Then
			assert.NilError(t, err)
			assert.Equal(t, matches, test.expected)
		})
	}
}

func TestClientSetPassword(t *testing.T) {
	for name, test := range map[string]struct {
		password string
		results  map[string]string
		expected string
	}{
		"sets the password": {
			"secret",
			map[string]string{"user.setpasswd": "0", "user.getpasswd": `"$5$hash"`, "user.checkpasswd": "true"},
			"",
		},
		"fails if passwd fails": {
			"secret",
			map[string]string{"user.setpasswd": "256"},
			"passwd failed with status 256",
		},
		"fails if the password is not the new one": {
			"secret",
			map[string]string{"user.setpasswd": "0", "user.getpasswd": `"$5$hash"`, "user.checkpasswd": "null"},
			"does not accept the new password",
		},
		"rejects an empty password":    {"", nil, "must not be empty"},
		"rejects a line break":         {"one\ntwo", nil, "control characters"},
		"rejects an option of echo":    {"-n", nil, "must not be"},
		"rejects many options of echo": {"-neE", nil, "must not be"},
	} {
		t.Run(name, func(t *testing.T) {
			// Given
			ctx := context.Background()
			client, close := authenticatedClient(t, ctx, respondToMethods(test.results))
			defer close()

			// When
			err := client.SetPassword(ctx, "root", test.password)

			// Then
			if test.expected == "" {
				assert.NilError(t, err)
				return
			}

			assert.ErrorContains(t, err, test.expected)
			assert.Check(t, !strings.Contains(err.Error(), "secret"))
		})
	}
}

// respondToMethods responds to requests for the sys library with the result for the method.
func respondToMethods(
	results map[string]string,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Method string `json:"method"`
		}
		err := json.NewDecoder(r.Body).Decode(&body)
		result, ok := results[body.Method]
		if err != nil || r.URL.Path != "/cgi-bin/luci/rpc/sys" || !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		fmt.Fprintf(w, `{"result": %s}`, result)
	})
}
