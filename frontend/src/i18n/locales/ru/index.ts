// User-facing modules are translated here; admin/operator modules reuse English
// (only the operator sees them). Keep the spread order identical to ../en/index.ts.
import adminAccessKeys from '../en/adminAccessKeys'
import mcp from '../en/mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from '../en/channelMonitorV2'
import batchImage from '../en/batchImage'
import admin from '../en/admin'
import misc from './misc'

export default {
  adminAccessKeys,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  admin,
  ...misc,
}
