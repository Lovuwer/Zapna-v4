import {
  createV5ApiGateway,
  type V5ApiGatewayOptions,
} from "../v5-api-gateway";

/**
 * Browser requests remain same-origin at the Operator. The standalone V5 API
 * owns authorization, source rows, durable preparation and publication state;
 * this module is transport only.
 */
export function createMappingProfileGateway(options: V5ApiGatewayOptions = {}) {
  return createV5ApiGateway(options);
}

export const handleMappingProfileGateway = createMappingProfileGateway();
