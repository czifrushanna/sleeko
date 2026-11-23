// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package dfparse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPins(t *testing.T) {
	cases := []struct {
		name string
		run  string
		want []PackageInstall
	}{
		{"apt and pip pins, unpinned ones left out", "apt-get install -y curl=7.88.1-10 git && pip install flask==3.0.3 requests",
			[]PackageInstall{pkg(ManagerApt, "curl", "7.88.1-10", "curl=7.88.1-10"), pkg(ManagerPip, "flask", "3.0.3", "flask==3.0.3")}},

		{"apk add with a virtual package", "apk add --no-cache --virtual .build-deps gcc=13.2.1_git20231014-r0 musl-dev openssl~3.1",
			[]PackageInstall{pkg(ManagerApk, "gcc", "13.2.1_git20231014-r0", "gcc=13.2.1_git20231014-r0")}},
		{"apk del pins nothing", "apk del curl=8.5.0-r0", nil},

		{"npm install, scoped and unscoped", "npm install -g @angular/cli@17.3.8 typescript@5.4.5 eslint@latest left-pad@^1.3.0",
			[]PackageInstall{pkg(ManagerNpm, "@angular/cli", "17.3.8", "@angular/cli@17.3.8"), pkg(ManagerNpm, "typescript", "5.4.5", "typescript@5.4.5")}},
		{"npm ci installs from the lock file", "npm ci && npm i serve@14.2.3",
			[]PackageInstall{pkg(ManagerNpm, "serve", "14.2.3", "serve@14.2.3")}},
		{"yarn global add and pnpm add", "yarn global add pm2@5.3.1 && pnpm add -D vite@5.2.11",
			[]PackageInstall{pkg(ManagerNpm, "pm2", "5.3.1", "pm2@5.3.1"), pkg(ManagerNpm, "vite", "5.2.11", "vite@5.2.11")}},
		{"yarn install installs from the lock file", "yarn install --frozen-lockfile", nil},

		{"gem install -v for one gem, name:version for several", "gem install bundler -v 2.4.22 && gem install rake:13.1.0 rack",
			[]PackageInstall{pkg(ManagerGem, "bundler", "2.4.22", "bundler"), pkg(ManagerGem, "rake", "13.1.0", "rake:13.1.0")}},
		{"gem version constraint is not a pin", "gem install bundler -v '~> 2.4'", nil},

		{"go install at a version, not at latest", "go install github.com/a/b/cmd/x@v1.2.3 golang.org/x/tools/gopls@latest",
			[]PackageInstall{pkg(ManagerGo, "github.com/a/b/cmd/x", "v1.2.3", "github.com/a/b/cmd/x@v1.2.3")}},
		{"go build pins nothing", "go build -o /app ./cmd/app", nil},

		{"variables are not pins", "apk add curl=$CURL_VERSION && npm install x@${X}", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, err := Parse("FROM debian\nRUN " + c.run + "\n")
			require.NoError(t, err)
			require.Equal(t, c.want, f.Pins())
		})
	}
}
